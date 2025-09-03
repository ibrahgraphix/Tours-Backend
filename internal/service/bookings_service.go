package service

import (
	"errors"
	"strings"

	"go-backend/internal/model"
	"go-backend/internal/repository"
)

type BookingsService interface {
	CreateBooking(booking *model.Booking, requesterCompanyID int) error
	GetBookingsByEmail(email string, requesterCompanyID int) ([]model.BookingSummary, error)
	CancelBooking(id string) error
}

type bookingsService struct {
	repo repository.BookingsRepository
}

func NewBookingsService(r repository.BookingsRepository) BookingsService {
	return &bookingsService{repo: r}
}

func (s *bookingsService) CreateBooking(b *model.Booking, requesterCompanyID int) error {
	if b.TourID <= 0 {
		return errors.New("tour_id is required")
	}
	if strings.TrimSpace(b.FullName) == "" {
		return errors.New("full_name is required")
	}
	if strings.TrimSpace(b.Email) == "" {
		return errors.New("email is required")
	}
	if b.NumberOfPeople <= 0 {
		return errors.New("number_of_people must be > 0")
	}

	// Validate tour exists and belongs to the requester's company
	tour, err := s.repo.GetTourByID(b.TourID)
	if err != nil {
		return err
	}
	if tour == nil {
		return errors.New("tour not found")
	}

	// FIX: tour.CompanyID is a *int while requesterCompanyID is int
	// Ensure we nil-check before dereferencing.
	if tour.CompanyID == nil || *tour.CompanyID != requesterCompanyID {
		return errors.New("tour does not belong to your company")
	}

	if b.Status == "" {
		b.Status = "unpaid"
	}
	// ensure booking has company id set
	b.CompanyID = requesterCompanyID

	return s.repo.CreateBooking(b)
}

func (s *bookingsService) GetBookingsByEmail(email string, requesterCompanyID int) ([]model.BookingSummary, error) {
	if strings.TrimSpace(email) == "" {
		return nil, errors.New("email is required")
	}
	return s.repo.GetBookingsByEmailAndCompany(email, requesterCompanyID)
}

func (s *bookingsService) CancelBooking(id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("booking id is required")
	}
	return s.repo.CancelBooking(id)
}
