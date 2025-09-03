package model

import "time"

type SignUpRequest struct {
	Email        string `json:"email"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	MobileNumber string `json:"mobile_number"`
	Password     string `json:"password"`
	Role         string `json:"role,omitempty"`
	CompanyID    *int   `json:"company_id,omitempty"`
	CompanyName  string `json:"company_name,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type User struct {
	ID                int        `json:"id"`
	FirstName         string     `json:"first_name"`
	LastName          string     `json:"last_name"`
	Email             string     `json:"email"`
	Password          string     `json:"password"`
	MobileNumber      string     `json:"mobile_number"`
	Role              string     `json:"role"`
	CompanyID         *int       `json:"company_id,omitempty"`
	IsSuperAdmin      bool       `json:"is_superadmin"`
	IsVerified        bool       `json:"is_verified"`
	VerificationToken *string    `json:"verification_token,omitempty"`
	RefreshToken      *string    `json:"refresh_token,omitempty"` // stored server-side for rotation/revocation
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
