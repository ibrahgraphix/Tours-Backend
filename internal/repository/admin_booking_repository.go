package repository

import (
	"database/sql"
	"go-backend/internal/model"
	"strconv"
	"time"
)

type AdminBookingRepository interface {
	GetAll(companyID int) ([]model.AdminBooking, error)
	Update(id int, status *string, numberOfPeople *int, companyID int) error
	Delete(id int, companyID int) error
}

type adminBookingRepository struct {
	db *sql.DB
}

func NewAdminBookingRepository(db *sql.DB) AdminBookingRepository {
	return &adminBookingRepository{db: db}
}

func (r *adminBookingRepository) GetAll(companyID int) ([]model.AdminBooking, error) {
	// Exclude bookings marked as 'deleted' so admin "deletes" are not shown.
	// Include bookings.tour_name_snapshot so we can show the original tour name.
	// Also LEFT JOIN payments to fall back to payments.tour_name if both snapshot and tours.name are NULL.
	query := `
		SELECT 
			b.id,
			b.full_name,
			b.email,
			t.name AS tour_name,
			b.tour_name_snapshot,
			p.tour_name AS payment_tour_name,
			t.date,
			b.number_of_people,
			b.status,
			b.created_at
		FROM bookings b
		LEFT JOIN tours t ON b.tour_id = t.id
		LEFT JOIN payments p ON p.booking_id = b.id
		WHERE b.company_id = $1
		  AND COALESCE(b.status, '') != 'deleted'
		ORDER BY b.created_at DESC
	`

	rows, err := r.db.Query(query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []model.AdminBooking
	for rows.Next() {
		var bk model.AdminBooking

		// Use nullable types to avoid Scan errors when DB has NULLs
		var (
			sqlDate          sql.NullTime
			sqlFullName      sql.NullString
			sqlEmail         sql.NullString
			sqlTourName      sql.NullString // from tours table (may be NULL if tour deleted)
			sqlTourSnapshot  sql.NullString // snapshot stored on booking (may be NULL)
			sqlPaymentTour   sql.NullString // tour name saved on payments (may be NULL)
			sqlNumPeople     sql.NullInt64
			sqlStatus        sql.NullString
			sqlCreatedAt     sql.NullTime
			sqlID            sql.NullInt64
		)

		if err := rows.Scan(
			&sqlID,
			&sqlFullName,
			&sqlEmail,
			&sqlTourName,
			&sqlTourSnapshot,
			&sqlPaymentTour,
			&sqlDate,
			&sqlNumPeople,
			&sqlStatus,
			&sqlCreatedAt,
		); err != nil {
			return nil, err
		}

		if sqlID.Valid {
			bk.ID = int(sqlID.Int64)
		}
		if sqlFullName.Valid {
			bk.FullName = sqlFullName.String
		}
		if sqlEmail.Valid {
			bk.Email = sqlEmail.String
		}

		// Prefer snapshot if available, otherwise use joined tour name, otherwise use payment's stored tour name.
		if sqlTourSnapshot.Valid && sqlTourSnapshot.String != "" {
			bk.TourName = sqlTourSnapshot.String
		} else if sqlTourName.Valid && sqlTourName.String != "" {
			bk.TourName = sqlTourName.String
		} else if sqlPaymentTour.Valid && sqlPaymentTour.String != "" {
			bk.TourName = sqlPaymentTour.String
		} else {
			bk.TourName = ""
		}

		if sqlDate.Valid {
			bk.Date = sqlDate.Time
		}
		if sqlNumPeople.Valid {
			bk.NumberOfPeople = int(sqlNumPeople.Int64)
		}
		if sqlStatus.Valid {
			bk.Status = sqlStatus.String
		}
		if sqlCreatedAt.Valid {
			bk.CreatedAt = sqlCreatedAt.Time
		} else {
			// fallback to zero time; okay because model.AdminBooking.CreatedAt is time.Time
			bk.CreatedAt = time.Time{}
		}

		bookings = append(bookings, bk)
	}
	return bookings, nil
}

func (r *adminBookingRepository) Update(id int, status *string, numberOfPeople *int, companyID int) error {
	query := `UPDATE bookings SET `
	args := []interface{}{}
	argIndex := 1

	// Build SET clause only for provided fields
	if status != nil {
		query += "status = $" + strconv.Itoa(argIndex)
		args = append(args, *status)
		argIndex++
	}

	if numberOfPeople != nil {
		if len(args) > 0 {
			query += ", "
		}
		query += "number_of_people = $" + strconv.Itoa(argIndex)
		args = append(args, *numberOfPeople)
		argIndex++
	}

	// ensure we always scope by id and company_id
	query += " WHERE id = $" + strconv.Itoa(argIndex) + " AND company_id = $" + strconv.Itoa(argIndex+1)
	args = append(args, id, companyID)

	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *adminBookingRepository) Delete(id int, companyID int) error {
	// Soft-delete: mark booking as 'deleted' instead of physically removing the row.
	// This preserves related payments (no cascade) and keeps history/audit intact.
	res, err := r.db.Exec(`UPDATE bookings SET status = 'deleted', updated_at = NOW() WHERE id = $1 AND company_id = $2`, id, companyID)
	if err != nil {
		return err
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
