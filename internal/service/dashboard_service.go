package service

import (
	"time"

	"go-backend/internal/model"
	"go-backend/internal/repository"
)

// Note: This service aggregates existing repository data into dashboard-ready numbers.

type AdminDashboardService interface {
	GetDashboardData(companyID int) (*model.DashboardData, error)
}

type adminDashboardService struct {
	PaymentRepo repository.AdminPaymentRepository
	BookingRepo repository.AdminBookingRepository
	TourRepo    repository.AdminToursRepository
}

func NewAdminDashboardService(
	pRepo repository.AdminPaymentRepository,
	bRepo repository.AdminBookingRepository,
	tRepo repository.AdminToursRepository,
) AdminDashboardService {
	return &adminDashboardService{
		PaymentRepo: pRepo,
		BookingRepo: bRepo,
		TourRepo:    tRepo,
	}
}

func (s *adminDashboardService) GetDashboardData(companyID int) (*model.DashboardData, error) {
	// Fetch raw lists from repositories (they return slices already scoped to company)
	tours, err := s.TourRepo.GetAll(companyID)
	if err != nil {
		return nil, err
	}

	bookings, err := s.BookingRepo.GetAll(companyID)
	if err != nil {
		return nil, err
	}

	payments, err := s.PaymentRepo.GetAll(companyID)
	if err != nil {
		return nil, err
	}

	// total tours
	totalTours := len(tours)

	// upcoming tours (tour.Date > now). Many Tour structs store time.Time in Date.
	now := time.Now()
	upcoming := 0
	for _, t := range tours {
		// Defensive: prefer a Date field if available
		// assume model.Tour has Date time.Time; if zero, skip
		if !t.Date.IsZero() && t.Date.After(now) {
			upcoming++
		}
	}

	// total bookings
	totalBookings := len(bookings)

	// monthly bookings counts (index 0 => Jan)
	monthlyBookings := make([]int, 12)
	for _, b := range bookings {
		// assume model.AdminBooking has CreatedAt time.Time
		if b.CreatedAt.IsZero() {
			continue
		}
		m := b.CreatedAt.Month() - 1 // time.Month is 1..12
		if m >= 0 && int(m) < 12 {
			monthlyBookings[int(m)]++
		}
	}

	// payments total and monthly totals
	paymentsReceived := 0.0
	monthlyPayments := make([]float64, 12)
	for _, p := range payments {
		amount := p.Amount
		paymentsReceived += amount

		// payment date may be stored in p.Date (time.Time) or created_at; assume p.Date
		date := p.Date
		if date.IsZero() {
			// fallback: if model.Payment has CreatedAt, try that (not all models do)
			if !p.CreatedAt.IsZero() {
				date = p.CreatedAt
			}
		}
		if !date.IsZero() {
			m := date.Month() - 1
			if m >= 0 && int(m) < 12 {
				monthlyPayments[int(m)] += amount
			}
		}
	}

	// Build response using the model.DashboardData struct
	out := &model.DashboardData{
		TotalTours:       totalTours,
		UpcomingTours:    upcoming,
		TotalBookings:    totalBookings,
		PaymentsReceived: paymentsReceived,
		MonthlyBookings:  monthlyBookings,
		MonthlyPayments:  monthlyPayments,
	}

	return out, nil
}
