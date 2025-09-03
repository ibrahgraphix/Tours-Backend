package handler

import (
	"net/http"

	"go-backend/internal/service"
	"go-backend/internal/util"

	"github.com/gin-gonic/gin"
)

type AdminDashboardHandler struct {
	DashboardService service.AdminDashboardService
}

func NewAdminDashboardHandler(s service.AdminDashboardService) *AdminDashboardHandler {
	return &AdminDashboardHandler{DashboardService: s}
}

// GET /api/admin/dashboard
// Uses company id from context (same as other admin handlers)
func (h *AdminDashboardHandler) GetDashboard(c *gin.Context) {
	companyID, ok := util.GetCompanyIDFromContext(c)
	if !ok || companyID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized: company context missing"})
		return
	}

	data, err := h.DashboardService.GetDashboardData(companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to load dashboard data",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, data)
}
