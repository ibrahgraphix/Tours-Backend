package repository

import (
	"database/sql"
	"errors"
	"go-backend/internal/model"
	"time"
)

var (
	ErrEmailAlreadyExists = errors.New("email already in use")
	ErrDBUnavailable      = errors.New("database unavailable")
)

type SignUpDBService struct {
	DB *sql.DB
}

func (s *SignUpDBService) IsEmailExists(email string) (bool, error) {
	var count int
	err := s.DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = $1", email).Scan(&count)
	if err != nil {
		if err == sql.ErrConnDone {
			return false, ErrDBUnavailable
		}
		return false, err
	}
	return count > 0, nil
}

func (s *SignUpDBService) GetOrCreateCompany(name string) (int, error) {
	var id int
	err := s.DB.QueryRow("SELECT id FROM companies WHERE name = $1", name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	err = s.DB.QueryRow("INSERT INTO companies (name, created_at) VALUES ($1, NOW()) RETURNING id", name).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *SignUpDBService) CreateUser(user model.User) error {
	role := user.Role
	if role == "" {
		role = "customer"
	}

	query := `
        INSERT INTO users (
            first_name,
            last_name,
            email,
            password,
            mobile_number,
            role,
            company_id,
            is_superadmin,
            is_verified,
            verification_token,
            refresh_token,
            created_at,
            updated_at
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, FALSE, $8, $9, $10, NOW(), NOW())
    `

	var companyVal interface{}
	if user.CompanyID != nil {
		companyVal = *user.CompanyID
	} else {
		companyVal = nil
	}

	_, err := s.DB.Exec(query,
		user.FirstName,
		user.LastName,
		user.Email,
		user.Password,
		user.MobileNumber,
		role,
		companyVal,
		user.IsVerified,
		user.VerificationToken,
		user.RefreshToken,
	)
	if err != nil {
		if err == sql.ErrConnDone {
			return ErrDBUnavailable
		}
		// If DB returned unique constraint violation you can detect it here (driver-specific)
		return err
	}
	return nil
}

// VerifyUserByToken marks the user verified and clears verification_token
func (s *SignUpDBService) VerifyUserByToken(token string) (bool, error) {
	res, err := s.DB.Exec("UPDATE users SET is_verified = TRUE, verification_token = NULL, updated_at = NOW() WHERE verification_token = $1 AND is_verified = FALSE", token)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// UpdateRefreshToken sets the user's refresh token (store token string or hash)
func (s *SignUpDBService) UpdateRefreshToken(userID int, refreshToken string) error {
	_, err := s.DB.Exec("UPDATE users SET refresh_token = $1, updated_at = NOW() WHERE id = $2", refreshToken, userID)
	return err
}

// ClearRefreshToken clears the refresh token for user (logout)
func (s *SignUpDBService) ClearRefreshToken(userID int) error {
	_, err := s.DB.Exec("UPDATE users SET refresh_token = NULL, updated_at = NOW() WHERE id = $1", userID)
	return err
}

// GetUserByVerificationToken (optional helper)
func (s *SignUpDBService) GetUserByVerificationToken(token string) (*model.User, error) {
	var user model.User
	var companyNull sql.NullInt64
	var refreshToken sql.NullString
	var verToken sql.NullString

	err := s.DB.QueryRow(`SELECT id, first_name, last_name, email, password, mobile_number, role, company_id, is_superadmin, is_verified, verification_token, refresh_token, created_at, updated_at
	                      FROM users WHERE verification_token = $1 LIMIT 1`, token).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.Password,
		&user.MobileNumber,
		&user.Role,
		&companyNull,
		&user.IsSuperAdmin,
		&user.IsVerified,
		&verToken,
		&refreshToken,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if companyNull.Valid {
		v := int(companyNull.Int64)
		user.CompanyID = &v
	}
	if verToken.Valid {
		t := verToken.String
		user.VerificationToken = &t
	}
	if refreshToken.Valid {
		rt := refreshToken.String
		user.RefreshToken = &rt
	}
	return &user, nil
}

// GetUserByID returns the user by id (similar to GetUserByEmail but by id)
func (s *SignUpDBService) GetUserByID(userID int) (*model.User, error) {
	var user model.User
	var companyNull sql.NullInt64
	var verToken sql.NullString
	var refreshToken sql.NullString

	err := s.DB.QueryRow(`SELECT id, first_name, last_name, email, password, mobile_number, role, company_id, is_superadmin, is_verified, verification_token, refresh_token, created_at, updated_at
	                      FROM users WHERE id = $1 LIMIT 1`, userID).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.Password,
		&user.MobileNumber,
		&user.Role,
		&companyNull,
		&user.IsSuperAdmin,
		&user.IsVerified,
		&verToken,
		&refreshToken,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if companyNull.Valid {
		v := int(companyNull.Int64)
		user.CompanyID = &v
	}
	if verToken.Valid {
		t := verToken.String
		user.VerificationToken = &t
	}
	if refreshToken.Valid {
		rt := refreshToken.String
		user.RefreshToken = &rt
	}
	// Ensure timestamps
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now()
	}
	if user.UpdatedAt.IsZero() {
		user.UpdatedAt = user.CreatedAt
	}
	return &user, nil
}

// GetUserByRefreshToken - find user with given refresh token string
func (s *SignUpDBService) GetUserByRefreshToken(token string) (*model.User, error) {
	var user model.User
	var companyNull sql.NullInt64
	var verToken sql.NullString
	var refreshToken sql.NullString

	err := s.DB.QueryRow(`SELECT id, first_name, last_name, email, password, mobile_number, role, company_id, is_superadmin, is_verified, verification_token, refresh_token, created_at, updated_at
	                      FROM users WHERE refresh_token = $1 LIMIT 1`, token).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.Password,
		&user.MobileNumber,
		&user.Role,
		&companyNull,
		&user.IsSuperAdmin,
		&user.IsVerified,
		&verToken,
		&refreshToken,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if companyNull.Valid {
		v := int(companyNull.Int64)
		user.CompanyID = &v
	}
	if verToken.Valid {
		t := verToken.String
		user.VerificationToken = &t
	}
	if refreshToken.Valid {
		rt := refreshToken.String
		user.RefreshToken = &rt
	}
	// Ensure timestamps
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now()
	}
	if user.UpdatedAt.IsZero() {
		user.UpdatedAt = user.CreatedAt
	}
	return &user, nil
}
