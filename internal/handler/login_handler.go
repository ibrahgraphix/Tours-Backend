package handler

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"go-backend/internal/constants"
	"go-backend/internal/model"
	"go-backend/internal/repository"
	"go-backend/internal/service"
	"go-backend/internal/util"

	"github.com/gin-gonic/gin"
)

type LoginHandler struct {
	LoginService *service.LoginService
	SignUpDB     *repository.SignUpDBService // optional: used to store refresh token
}

func (h *LoginHandler) Login(c *gin.Context) {
	var req model.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"Message":   constants.MsgInvalidRequest,
				"errorCode": constants.CodeInvalidRequest,
			},
		})
		return
	}

	user, err := h.LoginService.Login(req.Email, req.Password)
	if err != nil {
		switch err {
		case service.ErrAuthenticationFailed:
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error": gin.H{
					"Message":   constants.MsgEmailNotFound,
					"errorCode": constants.CodeInvalidCredentials, // 100
				},
			})
			return
		case service.ErrPasswordIncorrect:
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": gin.H{
					"Message":   constants.MsgPasswordIncorrect,
					"errorCode": constants.CodePasswordIncorrect, // 101
				},
			})
			return
		case service.ErrEmailNotVerified:
			// constants for email not verified may not exist; use numeric code 102
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error": gin.H{
					"Message":   "Please verify your email before logging in.",
					"errorCode": 102,
				},
			})
			return
		default:
			// Log the error server-side to find the root cause of 500s
			fmt.Printf("LoginService error: %+v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error": gin.H{
					"Message":   constants.MsgInternalServerError,
					"errorCode": constants.CodeInternalError,
				},
			})
			return
		}
	}

	// Build token payload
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

	// Access token expiry (minutes) from env or default to 30 minutes
	accessExpMin := 30
	if s := os.Getenv("ACCESS_TOKEN_MINUTES"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			accessExpMin = v
		}
	}
	accessToken, err := util.GenerateAccessToken(payload, time.Minute*time.Duration(accessExpMin))
	if err != nil {
		fmt.Printf("GenerateAccessToken error: %+v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"Message":   constants.MsgInternalServerError,
				"errorCode": constants.CodeInternalError,
			},
		})
		return
	}

	// Refresh token expiry (days) from env or default to 7 days
	refreshDays := 7
	if s := os.Getenv("REFRESH_TOKEN_DAYS"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			refreshDays = v
		}
	}
	refreshToken, _, err := util.GenerateRefreshToken(user.ID, time.Hour*24*time.Duration(refreshDays))
	if err != nil {
		fmt.Printf("GenerateRefreshToken error: %+v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"Message":   constants.MsgInternalServerError,
				"errorCode": constants.CodeInternalError,
			},
		})
		return
	}

	// Store refresh token in DB if repository is available
	if h.SignUpDB != nil {
		if err := h.SignUpDB.UpdateRefreshToken(user.ID, refreshToken); err != nil {
			// Log but continue — failing to save refresh token is serious but we still can return access token
			fmt.Printf("UpdateRefreshToken error (user %d): %+v\n", user.ID, err)
			// still proceed - but inform in logs so you can fix DB issue
		}
	}

	// Set refresh token as secure HttpOnly cookie (secure=false for local dev; set to true in prod + HTTPS)
	isProduction := os.Getenv("APP_ENV") == "production"
	secureFlag := false
	if isProduction {
		secureFlag = true
	}
	// cookie lifetime in seconds
	cookieMaxAge := 60 * 60 * 24 * refreshDays
	c.SetCookie("refresh_token", refreshToken, cookieMaxAge, "/", "", secureFlag, true)

	// Success response
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": constants.MsgLoginSuccess,
		"data": gin.H{
			"user": gin.H{
				"id":             user.ID,
				"first_name":     user.FirstName,
				"last_name":      user.LastName,
				"email":          user.Email,
				"mobile_number":  user.MobileNumber,
				"role":           user.Role,
				"company_id":     companyID,
				"is_superadmin":  user.IsSuperAdmin,
			},
			"access_token": accessToken,
		},
	})
}
