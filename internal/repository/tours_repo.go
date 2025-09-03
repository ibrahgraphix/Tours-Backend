package repository

import (
	"database/sql"
	"go-backend/internal/model"
)

type ToursRepository struct {
	DB *sql.DB
}

func NewToursRepository(db *sql.DB) *ToursRepository {
	return &ToursRepository{DB: db}
}

// CreateTour will insert company_id as well
func (r *ToursRepository) CreateTour(tour *model.Tour) error {
	query := `INSERT INTO tours (name, description, date, price, image_url, company_id)
	          VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	var companyNull interface{}
	if tour.CompanyID != nil {
		companyNull = *tour.CompanyID
	} else {
		companyNull = nil
	}
	err := r.DB.QueryRow(query,
		tour.Name,
		tour.Description,
		tour.Date,
		tour.Price,
		tour.ImageURL,
		companyNull,
	).Scan(&tour.ID)
	return err
}

// GetAllTours returns all tours (used by superadmin or export)
func (r *ToursRepository) GetAllTours() ([]model.Tour, error) {
	query := `SELECT id, name, description, date, price, image_url, company_id FROM tours ORDER BY date`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// initialize empty slice so JSON encoding returns [] instead of null
	tours := make([]model.Tour, 0)

	for rows.Next() {
		var t model.Tour
		var companyNull sql.NullInt64
		if err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.Date, &t.Price, &t.ImageURL, &companyNull); err != nil {
			return nil, err
		}
		if companyNull.Valid {
			v := int(companyNull.Int64)
			t.CompanyID = &v
		} else {
			t.CompanyID = nil
		}
		tours = append(tours, t)
	}

	return tours, nil
}

// GetToursByCompany returns tours that belong to a specific company
func (r *ToursRepository) GetToursByCompany(companyID int) ([]model.Tour, error) {
	query := `SELECT id, name, description, date, price, image_url, company_id FROM tours WHERE company_id = $1 ORDER BY date`
	rows, err := r.DB.Query(query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// initialize empty slice so JSON encoding returns [] instead of null
	tours := make([]model.Tour, 0)

	for rows.Next() {
		var t model.Tour
		var companyNull sql.NullInt64
		if err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.Date, &t.Price, &t.ImageURL, &companyNull); err != nil {
			return nil, err
		}
		if companyNull.Valid {
			v := int(companyNull.Int64)
			t.CompanyID = &v
		} else {
			t.CompanyID = nil
		}
		tours = append(tours, t)
	}

	return tours, nil
}
