package repository

import (
	"database/sql"
	"go-backend/internal/model"
)

type BookingsRepository interface {
	CreateBooking(booking *model.Booking) error
	GetBookingsByEmailAndCompany(email string, companyID int) ([]model.BookingSummary, error)
	CancelBooking(id string) error
	GetTourByID(id int) (*model.Tour, error)
}

type bookingsRepository struct {
	db *sql.DB
}

func NewBookingsRepository(db *sql.DB) BookingsRepository {
	return &bookingsRepository{db: db}
}

func (r *bookingsRepository) CreateBooking(booking *model.Booking) error {
	query := `
		INSERT INTO bookings (tour_id, full_name, email, number_of_people, status, company_id)
		VALUES ($1, $2, $3, $4, COALESCE(NULLIF($5, ''), 'unpaid'), $6)
		RETURNING id, created_at, status
	`
	return r.db.QueryRow(query,
		booking.TourID,
		booking.FullName,
		booking.Email,
		booking.NumberOfPeople,
		booking.Status,
		booking.CompanyID,
	).Scan(&booking.ID, &booking.CreatedAt, &booking.Status)
}

func (r *bookingsRepository) GetBookingsByEmailAndCompany(email string, companyID int) ([]model.BookingSummary, error) {
	// If companyID == 0, do not apply company filter (useful for unauthenticated customers
	// who want to view bookings by email). When companyID != 0, apply strict company filter
	// so admins only see bookings for their company.
	var (
		rows *sql.Rows
		err  error
	)

	if companyID == 0 {
		query := `
			SELECT b.id, t.name AS tour_name, t.date, b.number_of_people, b.status
			FROM bookings b
			JOIN tours t ON t.id = b.tour_id
			WHERE b.email = $1
			ORDER BY b.created_at DESC
		`
		rows, err = r.db.Query(query, email)
	} else {
		query := `
			SELECT b.id, t.name AS tour_name, t.date, b.number_of_people, b.status
			FROM bookings b
			JOIN tours t ON t.id = b.tour_id
			WHERE b.email = $1 AND b.company_id = $2
			ORDER BY b.created_at DESC
		`
		rows, err = r.db.Query(query, email, companyID)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []model.BookingSummary
	for rows.Next() {
		var bk model.BookingSummary
		if err := rows.Scan(&bk.ID, &bk.TourName, &bk.Date, &bk.NumberOfPeople, &bk.Status); err != nil {
			return nil, err
		}
		bookings = append(bookings, bk)
	}
	return bookings, nil
}

func (r *bookingsRepository) CancelBooking(id string) error {
	query := `UPDATE bookings SET status = 'cancelled' WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

// helper: get tour by id (reuses tours table)
func (r *bookingsRepository) GetTourByID(id int) (*model.Tour, error) {
	query := `SELECT id, name, description, date, price, image_url, company_id FROM tours WHERE id = $1`
	var t model.Tour
	err := r.db.QueryRow(query, id).Scan(&t.ID, &t.Name, &t.Description, &t.Date, &t.Price, &t.ImageURL, &t.CompanyID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}
