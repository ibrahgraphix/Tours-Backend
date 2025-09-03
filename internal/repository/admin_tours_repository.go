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
