package service

import (
	"database/sql"
	"errors"
	"strings"

	"go-backend/internal/model"
	"go-backend/internal/repository"
)

type AdminBookingService interface {
	GetAll(companyID int) ([]model.AdminBooking, error)
	Update(id int, status *string, numberOfPeople *int, companyID int) error
	Delete(id int, companyID int) error
}

type adminBookingService struct {
	repo repository.AdminBookingRepository
}

func NewAdminBookingService(repo repository.AdminBookingRepository) AdminBookingService {
	return &adminBookingService{repo: repo}
}

func (s *adminBookingService) GetAll(companyID int) ([]model.AdminBooking, error) {
	// return bookings scoped to company; repository excludes deleted bookings
	return s.repo.GetAll(companyID)
}

func (s *adminBookingService) Update(id int, status *string, numberOfPeople *int, companyID int) error {
	// Fetch existing booking list for this company to check current status
	bookingList, err := s.repo.GetAll(companyID)
	if err != nil {
		return err
	}

	var existingBooking *model.AdminBooking
	for _, b := range bookingList {
		if b.ID == id {
			existingBooking = &b
			break
		}
	}

	if existingBooking == nil {
		return errors.New("booking not found")
	}

	// Admin cannot update cancelled or deleted bookings
	if (existingBooking.Status == "cancelled" || existingBooking.Status == "deleted") && status != nil {
		return errors.New("cannot update a cancelled or deleted booking")
	}

	// Validate status if provided
	if status != nil {
		sv := strings.ToLower(strings.TrimSpace(*status))
		switch sv {
		case "pending", "confirmed", "paid", "completed":
			*status = sv
		default:
			return errors.New("invalid status: must be pending, confirmed, paid, or completed")
		}
	}

	// Validate number of people
	if numberOfPeople != nil {
		if *numberOfPeople <= 0 {
			return errors.New("number_of_people must be greater than 0")
		}
	}

	// Call repository update with company scoping
	err = s.repo.Update(id, status, numberOfPeople, companyID)
	if err == sql.ErrNoRows {
		return errors.New("booking not found")
	}
	return err
}

func (s *adminBookingService) Delete(id int, companyID int) error {
	err := s.repo.Delete(id, companyID)
	if err == sql.ErrNoRows {
		return errors.New("booking not found")
	}
	return err
}
