package util

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetCompanyIDFromContext returns the company id found in Gin context or headers.
// It checks, in order:
// 1) "user_company_id" context key (set by auth middleware)
// 2) "company_id" context key (alternate key used elsewhere)
// 3) "X-Company-Id" request header (useful for quick testing)
// Returns (companyID, true) when found, otherwise (0, false).
func GetCompanyIDFromContext(c *gin.Context) (int, bool) {
	// check user_company_id
	if v, ok := c.Get("user_company_id"); ok {
		switch t := v.(type) {
		case int:
			return t, true
		case int64:
			return int(t), true
		case float64:
			return int(t), true
		}
	}

	// check company_id
	if v, ok := c.Get("company_id"); ok {
		switch t := v.(type) {
		case int:
			return t, true
		case int64:
			return int(t), true
		case float64:
			return int(t), true
		}
	}

	// fallback: header
	if hdr := c.GetHeader("X-Company-Id"); hdr != "" {
		if id, err := strconv.Atoi(hdr); err == nil && id > 0 {
			return id, true
		}
	}

	return 0, false
}
