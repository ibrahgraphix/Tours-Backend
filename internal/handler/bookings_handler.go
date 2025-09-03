package handler

import (
	"net/http"

	"go-backend/internal/model"
	"go-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type BookingsHandler struct {
	service service.BookingsService
}

func NewBookingsHandler(s service.BookingsService) *BookingsHandler {
	return &BookingsHandler{service: s}
}

func (h *BookingsHandler) CreateBooking(c *gin.Context) {
	// Try to obtain company_id from authenticated user (middleware sets user_company_id for logged-in users)
	companyAny, _ := c.Get("user_company_id")
	companyID, _ := companyAny.(int)

	var booking model.Booking
	if err := c.ShouldBindJSON(&booking); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}

	// If middleware didn't provide company_id (unauthenticated customer booking),
	// accept company_id from the request body (sent from frontend).
	if companyID == 0 {
		// request body should include booking.CompanyID (frontend provides it)
		if booking.CompanyID != 0 {
			companyID = booking.CompanyID
		} else {
			// nothing to associate booking with
			c.JSON(http.StatusBadRequest, gin.H{"error": "company_id required"})
			return
		}
	}

	// Ensure booking has company set (so DB rows have it)
	booking.CompanyID = companyID

	// Validate required booking fields (basic)
	if booking.TourID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tour_id required"})
		return
	}
	if booking.FullName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "full_name required"})
		return
	}
	if booking.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email required"})
		return
	}
	if booking.NumberOfPeople <= 0 {
		booking.NumberOfPeople = 1
	}

	// Call service to create booking
	if err := h.service.CreateBooking(&booking, companyID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "booking created",
		"booking": booking,
	})
}

func (h *BookingsHandler) GetBookingsByUser(c *gin.Context) {
	// GET /api/bookings/:email
	requestedEmail := c.Param("email")
	if requestedEmail == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email required"})
		return
	}

	authEmailAny, _ := c.Get("user_email")
	authEmail, _ := authEmailAny.(string)

	roleAny, _ := c.Get("user_role")
	role, _ := roleAny.(string)

	companyAny, _ := c.Get("user_company_id")
	companyID, _ := companyAny.(int)

	// customers can only fetch their own email bookings
	if role == "customer" && authEmail != requestedEmail {
		c.JSON(http.StatusForbidden, gin.H{"error": "customers can only view their own bookings"})
		return
	}
	// admins can query bookings of emails but only within their company (company filtering is applied below)
	// superadmin should not access company bookings endpoint
	if isSuperAny, _ := c.Get("user_is_superadmin"); isSuperAny == true {
		c.JSON(http.StatusForbidden, gin.H{"error": "super admin cannot access company bookings"})
		return
	}

	bookings, err := h.service.GetBookingsByEmail(requestedEmail, companyID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, bookings)
}

// PATCH /api/bookings/:id/cancel
func (h *BookingsHandler) CancelBooking(c *gin.Context) {
	// Optional: validate that the user cancelling belongs to the booking's company
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "booking id required"})
		return
	}
	// here we simply call service to cancel (could add company check if needed)
	if err := h.service.CancelBooking(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "booking cancelled"})
}
