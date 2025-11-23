package service

import (
	"database/sql"
	"errors"
	"fmt"
	"go-backend/internal/model"
	"go-backend/internal/repository"
	"go-backend/internal/util"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type AdminToursService interface {
	GetAllTours(companyID int) ([]model.Tour, error)
	DeleteTour(id int, companyID int) error
	AddTour(tour model.Tour, file multipart.File, fileHeader *multipart.FileHeader) error
}

type adminToursService struct {
	repo repository.AdminToursRepository
}

func NewAdminToursService(repo repository.AdminToursRepository) AdminToursService {
	return &adminToursService{repo: repo}
}

// Fetch all tours for a company
func (s *adminToursService) GetAllTours(companyID int) ([]model.Tour, error) {
	return s.repo.GetAll(companyID)
}

// DeleteTour: atomically copy tour snapshot into bookings (if missing), nullify related bookings' tour_id,
// delete the tour row, then attempt to delete image from Supabase (if present).
func (s *adminToursService) DeleteTour(id int, companyID int) error {
	// 0) fetch tour to ensure it exists (and to know image URL)
	tour, err := s.repo.GetByID(id, companyID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sql.ErrNoRows
		}
		return err
	}

	// 1) Attempt atomic delete with snapshot + nullify in DB transaction
	nullifiedCount, err := s.repo.DeleteWithNullify(id, companyID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sql.ErrNoRows
		}
		return fmt.Errorf("failed to delete tour with nullify: %w", err)
	}

	// Helpful debugging/logging — this will appear in server logs.
	fmt.Printf("DeleteTour: tour id=%d deleted; bookings nullified=%d\n", id, nullifiedCount)

	// 2) After DB commit, attempt to delete image from Supabase (best-effort)
	if tour.ImageURL != "" {
		if err := s.deleteSupabaseObjectByURL(tour.ImageURL); err != nil {
			// Log error and continue — we don't rollback DB if Supabase deletion fails
			fmt.Printf("warning: failed to delete image from supabase for tour %d: %v\n", id, err)
		}
	}

	return nil
}

// helper to parse object path from stored image URL and delete via Supabase REST API.
// Handles both absolute URLs and filename-only stored values.
func (s *adminToursService) deleteSupabaseObjectByURL(imageURL string) error {
	supabaseURL := strings.TrimSpace(os.Getenv("SUPABASE_URL"))
	supabaseKey := strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY"))
	bucketName := strings.TrimSpace(os.Getenv("SUPABASE_BUCKET_NAME"))

	if supabaseURL == "" || supabaseKey == "" || bucketName == "" {
		return errors.New("missing supabase env vars for delete")
	}

	// If the DB stored just a filename (no scheme), treat as object path directly
	if !strings.HasPrefix(imageURL, "http://") && !strings.HasPrefix(imageURL, "https://") {
		// remove leading slashes if any
		objPath := strings.TrimLeft(imageURL, "/")
		return s.deleteObject(bucketName, objPath, supabaseURL, supabaseKey)
	}

	// Normal case: parse the URL and try to locate the storage/object path
	const storageSegmentMarker = "/storage/v1/object/"
	if idx := strings.Index(imageURL, storageSegmentMarker); idx != -1 {
		storageSegment := imageURL[idx+len(storageSegmentMarker):] // e.g. "public/{bucket}/path" or "sign/{bucket}/path"
		storageSegment = strings.Trim(storageSegment, "/")
		parts := strings.SplitN(storageSegment, "/", 3)
		if len(parts) >= 2 {
			if parts[0] == "public" || parts[0] == "sign" || parts[0] == "authenticated" {
				if len(parts) < 3 {
					return fmt.Errorf("unexpected storage url format (missing object path)")
				}
				bucket := parts[1]
				objectPath := parts[2]
				objectPath = strings.SplitN(objectPath, "?", 2)[0]
				return s.deleteObject(bucket, objectPath, supabaseURL, supabaseKey)
			}
			// fallback: treat parts[0] as bucket
			bucket := parts[0]
			objectPath := ""
			if len(parts) >= 2 {
				objectPath = parts[1]
				if len(parts) > 2 {
					objectPath = parts[1] + "/" + parts[2]
				}
			}
			objectPath = strings.SplitN(objectPath, "?", 2)[0]
			return s.deleteObject(bucket, objectPath, supabaseURL, supabaseKey)
		}
	}

	// Last resort: try to parse URL path and find the bucket name
	u, err := url.Parse(imageURL)
	if err != nil {
		// if URL parse fails, bail
		return fmt.Errorf("cannot parse image url: %v", err)
	}

	pathParts := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i, p := range pathParts {
		if p == bucketName && i+1 < len(pathParts) {
			objPath := strings.Join(pathParts[i+1:], "/")
			objPath = strings.SplitN(objPath, "?", 2)[0]
			return s.deleteObject(bucketName, objPath, supabaseURL, supabaseKey)
		}
	}

	return fmt.Errorf("could not find storage object path in url")
}

// actual DELETE request to Supabase Storage API
func (s *adminToursService) deleteObject(bucket, objectPath, supabaseURL, supabaseKey string) error {
	// unescape so delete URL uses original object path
	if unescaped, err := url.PathUnescape(objectPath); err == nil {
		objectPath = unescaped
	}
	objectPath = strings.TrimLeft(objectPath, "/")
	// remove any query left just in case
	objectPath = strings.SplitN(objectPath, "?", 2)[0]

	deleteURL := fmt.Sprintf("%s/storage/v1/object/%s/%s", strings.TrimRight(supabaseURL, "/"), bucket, objectPath)

	req, err := http.NewRequest("DELETE", deleteURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create delete request: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+supabaseKey)
	if apiKey := os.Getenv("SUPABASE_ANON_KEY"); apiKey != "" {
		req.Header.Set("apikey", apiKey)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("delete http request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete failed: status=%d body=%s", resp.StatusCode, string(body))
	}
	return nil
}

// Add new tour: upload file to Supabase via util.UploadFileToSupabase, determine url, then save DB record.
func (s *adminToursService) AddTour(tour model.Tour, file multipart.File, fileHeader *multipart.FileHeader) error {
	// ensure file closed
	defer file.Close()

	// read file bytes
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("failed to read uploaded file: %v", err)
	}

	// determine content type from header if present
	contentType := fileHeader.Header.Get("Content-Type")

	// upload using util helper (now returns public URL)
	imageURL, err := util.UploadFileToSupabase(fileBytes, fileHeader.Filename, contentType)
	if err != nil {
		return fmt.Errorf("upload to supabase failed: %v", err)
	}

	// set url and save record
	tour.ImageURL = imageURL

	if err := s.repo.Create(tour); err != nil {
		return fmt.Errorf("failed to save tour: %v", err)
	}

	return nil
}
