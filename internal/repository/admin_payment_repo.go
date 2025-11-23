// paymentRepo.go
package repository

import (
	"database/sql"
	"fmt"
	"go-backend/internal/model"
	"strconv"
	"time"

	"github.com/xuri/excelize/v2"
)

type AdminPaymentRepository interface {
	GetAll(companyID int) ([]model.Payment, error)
	GetPaymentIDByBookingForCompany(bookingID int, companyID int) (int, error)
	VerifyPayment(id int, companyID int) error
	UpdatePayment(id int, amount float64, method string, companyID int) error
	CreatePayment(bookingID int, amount float64, method string, companyID int) (int, error)
	DeletePayment(id int, companyID int) error
	ExportPayments(companyID int) (*excelize.File, error)
}

type adminPaymentRepo struct {
	DB *sql.DB
}

func NewAdminPaymentRepository(db *sql.DB) AdminPaymentRepository {
	return &adminPaymentRepo{DB: db}
}

func (r *adminPaymentRepo) GetAll(companyID int) ([]model.Payment, error) {
	// Prefer payment.tour_name, then booking.tour_name_snapshot, then tours.name
	query := `
	SELECT 
		b.id AS booking_id,
		b.full_name AS customer_name,
		COALESCE(p.tour_name, b.tour_name_snapshot, t.name) AS tour_name,
		COALESCE(p.id, 0) AS id,
		COALESCE(p.amount, 0) AS amount,
		COALESCE(p.method, '') AS method,
		CASE 
		  WHEN p.id IS NOT NULL THEN COALESCE(p.status, 'paid') 
		  WHEN b.status = 'paid' THEN 'paid' 
		  ELSE 'unpaid' 
		END AS status,
		COALESCE(p.verified, false) AS verified,
		COALESCE(p.created_at, b.created_at) AS date
	FROM bookings b
	LEFT JOIN tours t ON t.id = b.tour_id
	LEFT JOIN payments p ON p.booking_id = b.id
	WHERE b.company_id = $1
	ORDER BY date DESC
	`
	rows, err := r.DB.Query(query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []model.Payment
	for rows.Next() {
		var (
			sqlBookingID  sql.NullInt64
			sqlCustomer   sql.NullString
			sqlTourName   sql.NullString
			sqlID         sql.NullInt64
			sqlAmount     sql.NullFloat64
			sqlMethod     sql.NullString
			sqlStatus     sql.NullString
			sqlVerified   sql.NullBool
			sqlDate       sql.NullTime
		)

		if err := rows.Scan(
			&sqlBookingID,
			&sqlCustomer,
			&sqlTourName,
			&sqlID,
			&sqlAmount,
			&sqlMethod,
			&sqlStatus,
			&sqlVerified,
			&sqlDate,
		); err != nil {
			return nil, err
		}

		var p model.Payment
		if sqlID.Valid {
			p.ID = int(sqlID.Int64)
		} else {
			p.ID = 0
		}
		if sqlBookingID.Valid {
			p.BookingID = int(sqlBookingID.Int64)
		}
		if sqlCustomer.Valid {
			p.CustomerName = sqlCustomer.String
		}
		if sqlTourName.Valid {
			p.TourName = sqlTourName.String
		} else {
			// Leave empty; frontend will display fallback if you prefer
			p.TourName = ""
		}
		if sqlAmount.Valid {
			p.Amount = sqlAmount.Float64
		}
		if sqlMethod.Valid {
			p.Method = sqlMethod.String
		}
		if sqlStatus.Valid {
			p.Status = sqlStatus.String
		}
		if sqlVerified.Valid {
			p.Verified = sqlVerified.Bool
		}
		if sqlDate.Valid {
			p.Date = sqlDate.Time
		} else {
			p.Date = time.Time{}
		}

		payments = append(payments, p)
	}
	return payments, nil
}

func (r *adminPaymentRepo) GetPaymentIDByBookingForCompany(bookingID int, companyID int) (int, error) {
	var id int
	// Ensure booking belongs to company
	err := r.DB.QueryRow(`
		SELECT p.id
		FROM payments p
		JOIN bookings b ON b.id = p.booking_id
		WHERE p.booking_id = $1 AND b.company_id = $2
		LIMIT 1
	`, bookingID, companyID).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return id, err
}

func (r *adminPaymentRepo) VerifyPayment(id int, companyID int) error {
	// Only verify if the payment belongs to a booking in this company
	res, err := r.DB.Exec(`
		UPDATE payments SET verified = true, status = 'paid'
		WHERE id = $1 AND EXISTS (SELECT 1 FROM bookings b WHERE b.id = payments.booking_id AND b.company_id = $2)
	`, id, companyID)
	if err != nil {
		return err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *adminPaymentRepo) UpdatePayment(id int, amount float64, method string, companyID int) error {
	res, err := r.DB.Exec(`
		UPDATE payments
		SET amount = $1, method = $2
		WHERE id = $3 AND EXISTS (SELECT 1 FROM bookings b WHERE b.id = payments.booking_id AND b.company_id = $4)
	`, amount, method, id, companyID)
	if err != nil {
		return err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *adminPaymentRepo) CreatePayment(bookingID int, amount float64, method string, companyID int) (int, error) {
	// Verify booking belongs to company and fetch customer + snapshot tour name (if any)
	var customerName sql.NullString
	var tourName sql.NullString
	err := r.DB.QueryRow(`
		SELECT b.full_name, COALESCE(b.tour_name_snapshot, t.name)
		FROM bookings b
		LEFT JOIN tours t ON t.id = b.tour_id
		WHERE b.id = $1 AND b.company_id = $2
		LIMIT 1
	`, bookingID, companyID).Scan(&customerName, &tourName)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("booking with id %d not found for your company", bookingID)
		}
		return 0, err
	}

	customer := ""
	tour := ""
	if customerName.Valid {
		customer = customerName.String
	}
	if tourName.Valid {
		tour = tourName.String
	}

	now := time.Now()
	status := "paid"
	var id int
	err = r.DB.QueryRow(
		`INSERT INTO payments (booking_id, amount, method, status, verified, created_at, customer_name, tour_name)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		bookingID, amount, method, status, false, now, customer, tour,
	).Scan(&id)
	return id, err
}

func (r *adminPaymentRepo) DeletePayment(id int, companyID int) error {
	res, err := r.DB.Exec(`
		DELETE FROM payments
		WHERE id = $1 AND EXISTS (SELECT 1 FROM bookings b WHERE b.id = payments.booking_id AND b.company_id = $2)
	`, id, companyID)
	if err != nil {
		return err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *adminPaymentRepo) ExportPayments(companyID int) (*excelize.File, error) {
	payments, err := r.GetAll(companyID)
	if err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	sheet := "Payments"
	f.NewSheet(sheet)

	headers := []string{"Booking ID", "Customer", "Tour", "Payment ID", "Amount", "Method", "Status", "Verified", "Date"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	for i, p := range payments {
		row := i + 2
		f.SetCellValue(sheet, "A"+strconv.Itoa(row), p.BookingID)
		f.SetCellValue(sheet, "B"+strconv.Itoa(row), p.CustomerName)
		f.SetCellValue(sheet, "C"+strconv.Itoa(row), p.TourName)
		f.SetCellValue(sheet, "D"+strconv.Itoa(row), p.ID)
		f.SetCellValue(sheet, "E"+strconv.Itoa(row), p.Amount)
		f.SetCellValue(sheet, "F"+strconv.Itoa(row), p.Method)
		f.SetCellValue(sheet, "G"+strconv.Itoa(row), p.Status)
		f.SetCellValue(sheet, "H"+strconv.Itoa(row), p.Verified)
		f.SetCellValue(sheet, "I"+strconv.Itoa(row), p.Date.Format("2006-01-02 15:04"))
	}

	return f, nil
}