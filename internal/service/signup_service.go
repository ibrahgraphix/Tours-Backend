package service

import (
	"errors"
	"fmt"
	"go-backend/internal/model"
	"go-backend/internal/repository"
	"go-backend/internal/util"
	"os"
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

	// Build verification link using VERIFICATION_URL_BASE (falls back to showing code)
	verificationBase := os.Getenv("VERIFICATION_URL_BASE")
	var verificationMessage string
	if verificationBase != "" {
		// include token query param so frontend can pick it and call backend verify if needed
		verificationURL := fmt.Sprintf("%s?token=%s", verificationBase, verCode)
		verificationMessage = fmt.Sprintf(
			"Welcome to ToursConnect!\n\nYour verification code is: %s\n\nClick the link to verify your account:\n%s\n\nIf you did not request this, ignore this email.",
			verCode, verificationURL,
		)
	} else {
		verificationMessage = fmt.Sprintf(
			"Your verification code is: %s\n\nEnter this code in the app to verify your account.\nIf you did not request this, ignore this email.",
			verCode,
		)
	}

	// send verification email with the 6-digit code (non-blocking for signup)
	if err := util.SendEmail(req.Email, "Your verification code", verificationMessage); err != nil {
		// Log failure but do not block signup - user still created; they can request resend.
		// Use fmt.Printf to ensure it shows up in simple server logs (Vercel).
		fmt.Printf("Failed to send verification email to %s: %v\n", req.Email, err)
	}

	return nil
}
