package repository

import (
	"database/sql"
	"errors"
	"go-backend/internal/model"
	"time"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type DBService struct {
	DB *sql.DB
}

func (s *DBService) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	var companyNull sql.NullInt64
	var verToken sql.NullString
	var refreshToken sql.NullString
	query := `SELECT id, first_name, last_name, email, password, mobile_number, role, company_id, is_superadmin, is_verified, verification_token, refresh_token, created_at, updated_at
              FROM users WHERE email = $1 LIMIT 1`

	err := s.DB.QueryRow(query, email).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.Password,
		&user.MobileNumber,
		&user.Role,
		&companyNull,
		&user.IsSuperAdmin,
		&user.IsVerified,        // still scanned for compatibility but ignored in logic
		&verToken,
		&refreshToken,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	if companyNull.Valid {
		v := int(companyNull.Int64)
		user.CompanyID = &v
	} else {
		user.CompanyID = nil
	}

	if verToken.Valid {
		tok := verToken.String
		user.VerificationToken = &tok
	}
	if refreshToken.Valid {
		rt := refreshToken.String
		user.RefreshToken = &rt
	}

	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now()
	}
	if user.UpdatedAt.IsZero() {
		user.UpdatedAt = user.CreatedAt
	}

	return &user, nil
}
