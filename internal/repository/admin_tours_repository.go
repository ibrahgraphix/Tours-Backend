package repository

import (
	"database/sql"
	"go-backend/internal/model"
	"time"
)

type AdminToursRepository interface {
	GetAll(companyID int) ([]model.Tour, error)
	GetByID(id int, companyID int) (*model.Tour, error)
	Delete(id int, companyID int) error
	Create(tour model.Tour) error

	// NEW: Nullify tour_id in bookings that reference this tour
	// This sets bookings.tour_id = NULL WHERE tour_id = $1
	NullifyBookingsTourID(tourID int) error

	// DeleteWithNullify: copy snapshot into bookings (if missing), nullify related bookings' tour_id,
	// delete the tour in a single transaction. Returns number of bookings nullified, or sql.ErrNoRows if tour not found.
	DeleteWithNullify(tourID int, companyID int) (int64, error)
}

type adminToursRepository struct {
	db *sql.DB
}

func NewAdminToursRepository(db *sql.DB) AdminToursRepository {
	return &adminToursRepository{db: db}
}

func (r *adminToursRepository) GetAll(companyID int) ([]model.Tour, error) {
	rows, err := r.db.Query("SELECT id, name, description, price, date, image_url, company_id, created_at, updated_at FROM tours WHERE company_id = $1", companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tours []model.Tour
	for rows.Next() {
		var t model.Tour
		if err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.Price, &t.Date, &t.ImageURL, &t.CompanyID, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tours = append(tours, t)
	}

	return tours, nil
}

func (r *adminToursRepository) GetByID(id int, companyID int) (*model.Tour, error) {
	var t model.Tour
	err := r.db.QueryRow("SELECT id, name, description, price, date, image_url, company_id, created_at, updated_at FROM tours WHERE id=$1 AND company_id=$2", id, companyID).
		Scan(&t.ID, &t.Name, &t.Description, &t.Price, &t.Date, &t.ImageURL, &t.CompanyID, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}
	return &t, nil
}

func (r *adminToursRepository) Delete(id int, companyID int) error {
	res, err := r.db.Exec("DELETE FROM tours WHERE id=$1 AND company_id=$2", id, companyID)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		// Return sql.ErrNoRows so callers can check with errors.Is(err, sql.ErrNoRows)
		return sql.ErrNoRows
	}
	return nil
}

func (r *adminToursRepository) Create(tour model.Tour) error {
	_, err := r.db.Exec(
		"INSERT INTO tours (name, description, price, date, image_url, company_id, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)",
		tour.Name, tour.Description, tour.Price, tour.Date, tour.ImageURL, tour.CompanyID, time.Now(), time.Now(),
	)
	return err
}

// NullifyBookingsTourID sets tour_id = NULL on bookings that reference the given tour.
// NOTE: this requires bookings.tour_id to be nullable in the DB schema.
func (r *adminToursRepository) NullifyBookingsTourID(tourID int) error {
	_, err := r.db.Exec("UPDATE bookings SET tour_id = NULL WHERE tour_id = $1", tourID)
	return err
}

// DeleteWithNullify performs the following in a single transaction:
//  - ensure the tour exists (id + company_id)
//  - set bookings.tour_name_snapshot = tour.name for bookings referencing the tour (if snapshot is null/empty)
//  - UPDATE bookings SET tour_id = NULL WHERE tour_id = $1
//  - DELETE FROM tours WHERE id = $1 AND company_id = $2
// Returns number of bookings nullified. Returns sql.ErrNoRows if tour wasn't found.
func (r *adminToursRepository) DeleteWithNullify(tourID int, companyID int) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}

	// ensure tour exists and belongs to company
	var exists bool
	err = tx.QueryRow("SELECT EXISTS (SELECT 1 FROM tours WHERE id=$1 AND company_id=$2)", tourID, companyID).Scan(&exists)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	if !exists {
		tx.Rollback()
		return 0, sql.ErrNoRows
	}

	// 1) set snapshot on bookings that reference this tour only if snapshot is empty/null
	//    This preserves any existing snapshot and fills missing ones.
	//    Use a subquery to read the tour name once.
	_, err = tx.Exec(`
		UPDATE bookings
		SET tour_name_snapshot = COALESCE(NULLIF(tour_name_snapshot, ''), (SELECT name FROM tours WHERE id = $1))
		WHERE tour_id = $1
	`, tourID)
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	// 2) nullify tour_id on bookings referencing this tour (so bookings remain but no longer reference tours.id)
	res, err := tx.Exec("UPDATE bookings SET tour_id = NULL WHERE tour_id = $1", tourID)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	// 3) delete tour row
	delRes, err := tx.Exec("DELETE FROM tours WHERE id=$1 AND company_id=$2", tourID, companyID)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	delRows, err := delRes.RowsAffected()
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	if delRows == 0 {
		tx.Rollback()
		return 0, sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return affected, nil
}
