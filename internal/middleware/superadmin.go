package middleware

import (
	"net/http"

	"go-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

var dbSvcGlobal *repository.DBService

// SetDB must be called once from main.go to provide DB access
func SetDB(d *repository.DBService) {
	dbSvcGlobal = d
}

// SuperAdminOnly verifies the caller is a super admin.
// It uses values set by AuthMiddleware (preferred). If those values are not found,
// it will fall back to checking DB using X-User-Email header.
func SuperAdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		// If AuthMiddleware already ran, it should have set "user_is_superadmin"
		if v, exists := c.Get("user_is_superadmin"); exists {
			if isSA, ok := v.(bool); ok && isSA {
				c.Next()
				return
			}
			c.JSON(http.StatusForbidden, gin.H{"success": false, "error": gin.H{"message": "super admin access required"}})
			c.Abort()
			return
		}

		// Fallback to DB check using X-User-Email (legacy)
		if dbSvcGlobal == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "server misconfiguration"}})
			c.Abort()
			return
		}

		email := c.GetHeader("X-User-Email")
		if email == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": gin.H{"message": "missing X-User-Email header"}})
			c.Abort()
			return
		}

		u, err := dbSvcGlobal.GetUserByEmail(email)
		if err != nil || u == nil {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "error": gin.H{"message": "forbidden"}})
			c.Abort()
			return
		}

		if !u.IsSuperAdmin {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "error": gin.H{"message": "super admin access required"}})
			c.Abort()
			return
		}

		// put standardized keys into context
		c.Set("user_id", u.ID)
		c.Set("user_email", u.Email)
		c.Set("user_role", u.Role)
		if u.CompanyID != nil {
			c.Set("user_company_id", *u.CompanyID)
		} else {
			c.Set("user_company_id", 0)
		}
		c.Set("user_is_superadmin", u.IsSuperAdmin)

		c.Next()
	}
}
