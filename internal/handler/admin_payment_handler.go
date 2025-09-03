package handler

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"

	"go-backend/internal/service"
	"go-backend/internal/util"

	"github.com/gin-gonic/gin"
)

// AdminPaymentHandler handles payment admin endpoints.
type AdminPaymentHandler struct {
	Svc service.AdminPaymentService
}

func NewAdminPaymentHandler(svc service.AdminPaymentService) *AdminPaymentHandler {
	return &AdminPaymentHandler{Svc: svc}
}

// GET /api/payments
// This endpoint is defensive: if service returns an error we log it and
// return an empty array (200) plus an X-Server-Warning header so the UI
// can still render partial data without crashing.
func (h *AdminPaymentHandler) GetAll(c *gin.Context) {
	companyID, ok := util.GetCompanyIDFromContext(c)
	if !ok || companyID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized: company context missing"})
		return
	}

	payments, err := h.Svc.GetAllPayments(companyID)
	if err != nil {
		// Log the full error server-side for debugging
		log.Printf("GetAllPayments error (company=%d): %v\n", companyID, err)

		// Respond with an empty array so frontend doesn't blow up;
		// also return a warning header that the client can optionally inspect.
		c.Header("X-Server-Warning", "payments-fetch-failed")
		c.JSON(http.StatusOK, []interface{}{})
		return
	}

	c.JSON(http.StatusOK, payments)
}

// POST /api/payments
func (h *AdminPaymentHandler) Create(c *gin.Context) {
	companyID, ok := util.GetCompanyIDFromContext(c)
	if !ok || companyID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized: company context missing"})
		return
	}

	var payload map[string]interface{}
	if err := c.BindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid payload", "error": err.Error()})
		return
	}

	// Extract booking id flexibly
	var bookingID int
	found := false
	for _, key := range []string{"booking_id", "bookingId", "BookingID", "booking"} {
		if v, ok := payload[key]; ok && !found {
			switch t := v.(type) {
			case float64:
				bookingID = int(t)
				found = true
			case string:
				if n, err := strconv.Atoi(t); err == nil {
					bookingID = n
					found = true
				}
			}
		}
	}

	if bookingID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid booking id"})
		return
	}

	// extract amount
	var amount float64
	if v, ok := payload["amount"]; ok {
		switch t := v.(type) {
		case float64:
			amount = t
		case string:
			if f, err := strconv.ParseFloat(t, 64); err == nil {
				amount = f
			}
		}
	} else if v, ok := payload["Amount"]; ok {
		switch t := v.(type) {
		case float64:
			amount = t
		case string:
			if f, err := strconv.ParseFloat(t, 64); err == nil {
				amount = f
			}
		}
	}

	// extract method
	var method string
	if v, ok := payload["method"]; ok {
		if s, ok := v.(string); ok {
			method = s
		}
	} else if v, ok := payload["Method"]; ok {
		if s, ok := v.(string); ok {
			method = s
		}
	}

	id, err := h.Svc.CreateOrUpdatePayment(bookingID, amount, method, companyID)
	if err != nil {
		log.Printf("CreateOrUpdatePayment error (company=%d, booking=%d): %v\n", companyID, bookingID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to save payment", "error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "payment saved", "id": id})
}

// PUT /api/payments/:id/update
func (h *AdminPaymentHandler) Update(c *gin.Context) {
	companyID, ok := util.GetCompanyIDFromContext(c)
	if !ok || companyID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized: company context missing"})
		return
	}

	id, _ := strconv.Atoi(c.Param("id"))
	if id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid payment id"})
		return
	}

	var payload struct {
		Amount float64 `json:"amount"`
		Method string  `json:"method"`
	}
	if err := c.BindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid payload"})
		return
	}

	if err := h.Svc.UpdatePayment(id, payload.Amount, payload.Method, companyID); err != nil {
		log.Printf("UpdatePayment error (company=%d, id=%d): %v\n", companyID, id, err)
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "payment updated"})
}

// PUT /api/payments/:id/verify
func (h *AdminPaymentHandler) Verify(c *gin.Context) {
	companyID, ok := util.GetCompanyIDFromContext(c)
	if !ok || companyID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized: company context missing"})
		return
	}

	id, _ := strconv.Atoi(c.Param("id"))
	if id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid payment id"})
		return
	}
	if err := h.Svc.VerifyPayment(id, companyID); err != nil {
		log.Printf("VerifyPayment error (company=%d, id=%d): %v\n", companyID, id, err)
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "payment verified"})
}

// DELETE /api/payments/:id
func (h *AdminPaymentHandler) Delete(c *gin.Context) {
	companyID, ok := util.GetCompanyIDFromContext(c)
	if !ok || companyID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized: company context missing"})
		return
	}

	id, _ := strconv.Atoi(c.Param("id"))
	if id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid payment id"})
		return
	}

	if err := h.Svc.DeletePayment(id, companyID); err != nil {
		// Return 404 if not found, otherwise 400 with error text
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"message": "payment not found"})
			return
		}
		log.Printf("DeletePayment error (company=%d, id=%d): %v\n", companyID, id, err)
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "payment deleted"})
}

// GET /api/payments/export
func (h *AdminPaymentHandler) Export(c *gin.Context) {
	companyID, ok := util.GetCompanyIDFromContext(c)
	if !ok || companyID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized: company context missing"})
		return
	}

	file, err := h.Svc.ExportPayments(companyID)
	if err != nil {
		log.Printf("ExportPayments error (company=%d): %v\n", companyID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to export payments", "error": err.Error()})
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=payments.xlsx")
	c.Header("File-Name", "payments.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")

	if err := file.Write(c.Writer); err != nil {
		log.Printf("Write excel file error (company=%d): %v\n", companyID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to write file", "error": err.Error()})
		return
	}
}
