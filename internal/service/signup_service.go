package service

import (
	"errors"
	"fmt"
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
		IsVerified:   false,
	}

	// generate a 6-digit verification code and store it in verification_token (string column)
	verCode := util.GenerateVerificationCode()
	user.VerificationToken = &verCode

	// company handling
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

	// send verification email with the 6-digit code (non-blocking)
	emailBody := fmt.Sprintf(
		"Your verification code is: %s\n\nEnter this code in the app to verify your account.\nIf you did not request this, ignore this email.",
		verCode,
	)
	if err := util.SendEmail(req.Email, "Your verification code", emailBody); err != nil {
		// Log failure but do not block signup - user still created; they can request resend.
		// You likely have a logging mechanism; use fmt for brevity (or replace with your logger).
		fmt.Printf("Failed to send verification email to %s: %v\n", req.Email, err)
	}

	return nil
}
