package util

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// UploadFileToSupabase uploads the given file bytes and returns the public URL (assuming public bucket).
// Uses these env vars: SUPABASE_URL, SUPABASE_SERVICE_ROLE_KEY, SUPABASE_BUCKET_NAME
// Assumes bucket is public; returns https://<supabase_url>/storage/v1/object/public/<bucket>/<filename>
func UploadFileToSupabase(fileBytes []byte, originalFilename, contentType string) (string, error) {
	supabaseURL := strings.TrimSpace(os.Getenv("SUPABASE_URL"))
	supabaseKey := strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY"))
	bucketName := strings.TrimSpace(os.Getenv("SUPABASE_BUCKET_NAME"))

	if supabaseURL == "" || supabaseKey == "" || bucketName == "" {
		return "", fmt.Errorf("missing SUPABASE_URL or SUPABASE_SERVICE_ROLE_KEY or SUPABASE_BUCKET_NAME env vars")
	}

	// safe filename
	timestamp := time.Now().Unix()
	safeFilename := fmt.Sprintf("%d-%s", timestamp, path.Base(originalFilename))
	safeFilename = strings.ReplaceAll(safeFilename, " ", "_")
	encodedFilename := url.PathEscape(safeFilename)

	// Determine content type if not provided
	if contentType == "" {
		contentType = http.DetectContentType(fileBytes)
		if contentType == "application/octet-stream" {
			ext := strings.ToLower(filepath.Ext(originalFilename))
			if ext != "" {
				if m := mime.TypeByExtension(ext); m != "" {
					contentType = m
				}
			}
		}
	}

	client := &http.Client{Timeout: 40 * time.Second}

	// Primary attempt: POST raw bytes to /storage/v1/object/{bucket}/{path}
	uploadURL := fmt.Sprintf("%s/storage/v1/object/%s/%s", strings.TrimRight(supabaseURL, "/"), bucketName, encodedFilename)
	req, err := http.NewRequest("POST", uploadURL, bytes.NewReader(fileBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create upload request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+supabaseKey)
	if apiKey := os.Getenv("SUPABASE_ANON_KEY"); apiKey != "" {
		req.Header.Set("apikey", apiKey)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("x-upsert", "true")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("upload request failed: %w", err)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode >= 400 {
		// primary failed — fallback to multipart form upload
		fallbackURL := fmt.Sprintf("%s/storage/v1/object/%s?name=%s&upsert=true", strings.TrimRight(supabaseURL, "/"), bucketName, url.QueryEscape(safeFilename))

		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		fw, err := w.CreateFormFile("file", safeFilename)
		if err != nil {
			return "", fmt.Errorf("fallback create form file error: %v | primaryBody: %s", err, string(bodyBytes))
		}
		if _, err := fw.Write(fileBytes); err != nil {
			return "", fmt.Errorf("fallback write file error: %v | primaryBody: %s", err, string(bodyBytes))
		}
		w.Close()

		freq, err := http.NewRequest("POST", fallbackURL, &b)
		if err != nil {
			return "", fmt.Errorf("failed to create fallback request: %v | primaryBody: %s", err, string(bodyBytes))
		}
		freq.Header.Set("Content-Type", w.FormDataContentType())
		freq.Header.Set("Authorization", "Bearer "+supabaseKey)
		if apiKey := os.Getenv("SUPABASE_ANON_KEY"); apiKey != "" {
			freq.Header.Set("apikey", apiKey)
		}

		fresp, err := client.Do(freq)
		if err != nil {
			return "", fmt.Errorf("fallback upload failed: %v | primaryBody: %s", err, string(bodyBytes))
		}
		fb, _ := io.ReadAll(fresp.Body)
		fresp.Body.Close()
		if fresp.StatusCode >= 400 {
			return "", fmt.Errorf("both uploads failed. primary_status=%d primary_body=%s ; fallback_status=%d fallback_body=%s",
				resp.StatusCode, string(bodyBytes), fresp.StatusCode, string(fb))
		}
		// fallback succeeded
	}

	// Construct and return public URL (absolute)
	publicURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s", strings.TrimRight(supabaseURL, "/"), bucketName, encodedFilename)
	return publicURL, nil
}

// ResolveImageURL converts a stored image reference (filename, relative path, or absolute URL)
// into an absolute URL that the frontend/browser can use. Since bucket is public, no signing needed.
func ResolveImageURL(stored string) (string, error) {
	if stored == "" {
		return "", fmt.Errorf("empty stored image reference")
	}

	// If it's already absolute, just return it
	if strings.HasPrefix(stored, "http://") || strings.HasPrefix(stored, "https://") {
		return stored, nil
	}

	supabaseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/")
	if supabaseURL == "" {
		return "", fmt.Errorf("SUPABASE_URL is not set")
	}
	bucketName := strings.TrimSpace(os.Getenv("SUPABASE_BUCKET_NAME"))
	if bucketName == "" {
		return "", fmt.Errorf("SUPABASE_BUCKET_NAME is not set")
	}

	// If stored is a path that begins with /storage/..., prefix project host
	if strings.HasPrefix(stored, "/storage/") || strings.HasPrefix(stored, "storage/") {
		// ensure leading slash
		if !strings.HasPrefix(stored, "/") {
			stored = "/" + stored
		}
		return supabaseURL + stored, nil
	}

	// Treat as filename/object path
	escaped := url.PathEscape(strings.TrimLeft(stored, "/"))

	// Return public URL
	public := fmt.Sprintf("%s/storage/v1/object/public/%s/%s", supabaseURL, bucketName, escaped)
	return public, nil
}