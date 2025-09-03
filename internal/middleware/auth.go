package middleware

import (
	"net/http"
	"strings"

	"go-backend/internal/repository"
	"go-backend/internal/util"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware loads user info into context. It supports two modes:
// 1) JWT in Authorization header (preferred): "Authorization: Bearer <token>"
// 2) Legacy: X-User-Email header (falls back to DB lookup using dbSvc).
//
// It sets these Gin context keys:
// - "user_id" (int)
// - "user_email" (string)
// - "user_role" (string)
// - "roles" ([]string)  -- convenience for role checks
// - "user_company_id" (int)
// - "company_id" (int)  -- compatibility for handlers expecting this key
// - "user_is_superadmin" (bool)
func AuthMiddleware(dbSvc *repository.DBService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1) Try Authorization header (Bearer token)
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.Fields(authHeader)
			if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
				tokenStr := parts[1]
				payload, err := util.ParseToken(tokenStr)
				if err == nil && payload != nil {
					// set standardized context keys
					c.Set("user_id", payload.UserID)
					c.Set("user_email", payload.Email)
					c.Set("user_role", payload.Role)

					// roles convenience: convert single role string to slice
					if payload.Role != "" {
						c.Set("roles", []string{payload.Role})
					}

					// company id: set both user_company_id and company_id (handlers expect different keys)
					c.Set("user_company_id", payload.CompanyID)
					c.Set("company_id", payload.CompanyID)

					c.Set("user_is_superadmin", payload.IsSuperAdmin)
					c.Next()
					return
				}

				// if token present but invalid -> reject
				c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": gin.H{"message": "invalid auth token"}})
				c.Abort()
				return
			}
		}

		// 2) Fallback to legacy X-User-Email header and DB lookup (keeps backward compatibility)
		if dbSvc == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"message": "server misconfiguration"}})
			c.Abort()
			return
		}

		email := c.GetHeader("X-User-Email")
		if email == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": gin.H{"message": "missing auth (Authorization header or X-User-Email)"}})
			c.Abort()
			return
		}

		u, err := dbSvc.GetUserByEmail(email)
		if err != nil || u == nil {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "error": gin.H{"message": "forbidden"}})
			c.Abort()
			return
		}

		// set same standardized keys from DB user record
		c.Set("user_id", u.ID)
		c.Set("user_email", u.Email)
		c.Set("user_role", u.Role)
		if u.Role != "" {
			c.Set("roles", []string{u.Role})
		}

		if u.CompanyID != nil {
			c.Set("user_company_id", *u.CompanyID)
			c.Set("company_id", *u.CompanyID)
		} else {
			// ensure key exists (0 means no company)
			c.Set("user_company_id", 0)
			c.Set("company_id", 0)
		}
		c.Set("user_is_superadmin", u.IsSuperAdmin)

		c.Next()
	}
}
