package service

import (
	"errors"
	"go-backend/internal/model"
	"go-backend/internal/repository"
	"go-backend/internal/util"
)

type SignUpService struct {
	DB *repository.SignUpDBService
}

func (s *SignUpService) RegisterUser(req model.SignUpRequest) error {
	if req.FirstName == "" || req.LastName == "" || req.Email == "" || req.Password == "" || req.MobileNumber == "" {
		return errors.New("all fields are required")
	}

	if !util.IsValidEmail(req.Email) {
		return errors.New("invalid email format")
	}

	// password policy
	if !util.IsValidPassword(req.Password) {
		return errors.New("password must be at least 8 characters and include uppercase, lowercase, number and special char")
	}

	exists, err := s.DB.IsEmailExists(req.Email)
	if err != nil {
		return err
	}
	if exists {
		return repository.ErrEmailAlreadyExists
	}

	hashedPassword, err := util.HashPassword(req.Password)
	if err != nil {
		return err
	}

	role := "customer"
	user := model.User{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		Password:     hashedPassword,
		MobileNumber: req.MobileNumber,
		Role:         role,
		// Since verification workflow is removed, mark user verified immediately
		IsVerified:   true,
		// leave VerificationToken nil
	}

	// company handling (unchanged)
	if req.CompanyID != nil {
		user.CompanyID = req.CompanyID
	} else if req.CompanyName != "" {
		companyID, err := s.DB.GetOrCreateCompany(req.CompanyName)
		if err != nil {
			return err
		}
		user.CompanyID = &companyID
	}

	if err := s.DB.CreateUser(user); err != nil {
		return err
	}

	// Do NOT send verification email. Signup completes immediately.
	return nil
}
