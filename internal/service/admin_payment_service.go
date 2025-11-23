// paymentService.go
package service

import (
	"go-backend/internal/model"
	"go-backend/internal/repository"

	"github.com/xuri/excelize/v2"
)

type AdminPaymentService interface {
	GetAllPayments(companyID int) ([]model.Payment, error)
	VerifyPayment(id int, companyID int) error
	UpdatePayment(id int, amount float64, method string, companyID int) error
	CreateOrUpdatePayment(bookingID int, amount float64, method string, companyID int) (int, error)
	DeletePayment(id int, companyID int) error
	ExportPayments(companyID int) (*excelize.File, error)
}

type adminPaymentService struct {
	repo repository.AdminPaymentRepository
}

func NewAdminPaymentService(repo repository.AdminPaymentRepository) AdminPaymentService {
	return &adminPaymentService{repo: repo}
}

func (s *adminPaymentService) GetAllPayments(companyID int) ([]model.Payment, error) {
	return s.repo.GetAll(companyID)
}

func (s *adminPaymentService) VerifyPayment(id int, companyID int) error {
	return s.repo.VerifyPayment(id, companyID)
}

func (s *adminPaymentService) UpdatePayment(id int, amount float64, method string, companyID int) error {
	return s.repo.UpdatePayment(id, amount, method, companyID)
}

// CreateOrUpdatePayment prevents duplicates for same booking
func (s *adminPaymentService) CreateOrUpdatePayment(bookingID int, amount float64, method string, companyID int) (int, error) {
	// check if booking belongs to company and existing payment id
	existingID, err := s.repo.GetPaymentIDByBookingForCompany(bookingID, companyID)
	if err != nil {
		return 0, err
	}
	if existingID > 0 {
		// update existing payment
		err := s.repo.UpdatePayment(existingID, amount, method, companyID)
		return existingID, err
	}
	// create new payment (repo will verify booking belongs to company)
	return s.repo.CreatePayment(bookingID, amount, method, companyID)
}

func (s *adminPaymentService) DeletePayment(id int, companyID int) error {
	return s.repo.DeletePayment(id, companyID)
}

func (s *adminPaymentService) ExportPayments(companyID int) (*excelize.File, error) {
	return s.repo.ExportPayments(companyID)
}