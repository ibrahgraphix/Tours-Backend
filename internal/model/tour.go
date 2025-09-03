package model

import "time"

type Tour struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
	Price       float64   `json:"price"`
	ImageURL    string    `json:"image_url"`
	CompanyID   *int      `json:"company_id,omitempty"` // new: owner company id
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}

