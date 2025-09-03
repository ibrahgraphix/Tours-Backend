package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireRoles ensures the authenticated user has one of allowed roles.
// Uses "user_role" key set by AuthMiddleware.
func RequireRoles(allowed ...string) gin.HandlerFunc {
	roleAllowed := func(r interface{}) bool {
		rs, ok := r.(string)
		if !ok {
			return false
		}
		for _, a := range allowed {
			if rs == a {
				return true
			}
		}
		return false
	}

	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   gin.H{"message": "Unauthorized"},
			})
			return
		}
		if !roleAllowed(userRole) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   gin.H{"message": "Forbidden: insufficient privileges"},
			})
			return
		}
		c.Next()
	}
}
