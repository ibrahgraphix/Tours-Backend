package handler

import (
	"net/http"
	"os"
	"strconv"
	"time"

	"go-backend/internal/repository"
	"go-backend/internal/util"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	SignUpDB *repository.SignUpDBService
}

// VerifyEmail used to mark user verified via a token.
// Verification flow has been disabled: this endpoint is now a no-op that
// returns success (keeps compatibility if clients still call it).
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	// Accept token for compatibility, but do not attempt DB verification.
	// If you prefer to remove the endpoint entirely, you can delete this method and route.
	token := c.Query("token")
	if token == "" {
		// still return a friendly message for backward compatibility
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Email verification disabled. You can log in immediately."})
		return
	}

	// Optional: log token server-side if you want to inspect calls (do not expose token to client)
	// fmt.Printf("VerifyEmail called with token: %s\n", token)

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Email verification disabled. You can log in immediately."})
}

// VerifyCode accepts JSON { email, code } and previously marked user verified if matching.
// Since verification is disabled, this endpoint is now a no-op and always returns success
// (keeps compatibility so clients that post codes won't fail).
func (h *AuthHandler) VerifyCode(c *gin.Context) {
	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		// Return OK to maintain compatibility; client can proceed to login.
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Email verification disabled. You can log in immediately."})
		return
	}
	if req.Email == "" || req.Code == "" {
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Email verification disabled. You can log in immediately."})
		return
	}

	// Optional: log email/code for audits (avoid printing codes in production logs)
	// fmt.Printf("VerifyCode called for email=%s code=%s\n", req.Email, req.Code)

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Email verification disabled. You can log in immediately."})
}

// Refresh returns a new access token (and rotates refresh token)
func (h *AuthHandler) Refresh(c *gin.Context) {
	cookie, err := c.Cookie("refresh_token")
	if err != nil || cookie == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "no refresh token provided"})
		return
	}

	// we only need the userID here; use blank identifier for jti to avoid unused var
	userID, _, err := util.ValidateRefreshToken(cookie)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "invalid refresh token"})
		return
	}

	// Get user from DB and ensure stored refresh matches the provided cookie
	user, err := h.SignUpDB.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "user not found"})
		return
	}
	if user.RefreshToken == nil || *user.RefreshToken != cookie {
		// token mismatch -> possible reuse/revocation
		_ = h.SignUpDB.ClearRefreshToken(userID)
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "refresh token invalidated"})
		return
	}

	// generate new access token
	companyID := 0
	if user.CompanyID != nil {
		companyID = *user.CompanyID
	}
	payload := util.TokenPayload{
		UserID:       user.ID,
		Email:        user.Email,
		Role:         user.Role,
		CompanyID:    companyID,
		IsSuperAdmin: user.IsSuperAdmin,
	}

	accessExpMinStr := os.Getenv("ACCESS_TOKEN_MINUTES")
	accessExpMin := 30
	if accessExpMinStr != "" {
		if v, err := strconv.Atoi(accessExpMinStr); err == nil {
			accessExpMin = v
		}
	}
	accessToken, err := util.GenerateAccessToken(payload, time.Minute*time.Duration(accessExpMin))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "could not create token"})
		return
	}

	// rotate refresh token
	refreshExpDaysStr := os.Getenv("REFRESH_TOKEN_DAYS")
	refreshDays := 7
	if refreshExpDaysStr != "" {
		if v, err := strconv.Atoi(refreshExpDaysStr); err == nil {
			refreshDays = v
		}
	}
	newRefreshToken, _, err := util.GenerateRefreshToken(user.ID, time.Hour*24*time.Duration(refreshDays))
	if err == nil {
		_ = h.SignUpDB.UpdateRefreshToken(user.ID, newRefreshToken)
		c.SetCookie("refresh_token", newRefreshToken, 60*60*24*refreshDays, "/", "", false, true)
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "access_token": accessToken})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	// read cookie and clear DB value
	cookie, err := c.Cookie("refresh_token")
	if err == nil && cookie != "" {
		// try to find user by cookie and clear
		user, err := h.SignUpDB.GetUserByRefreshToken(cookie)
		if err == nil && user != nil {
			_ = h.SignUpDB.ClearRefreshToken(user.ID)
		}
	}

	// clear cookie on client
	c.SetCookie("refresh_token", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "logged out"})
}
