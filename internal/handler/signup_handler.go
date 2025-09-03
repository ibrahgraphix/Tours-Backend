package handler

import (
	"go-backend/internal/constants"
	"go-backend/internal/model"
	"go-backend/internal/repository"
	"go-backend/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type SignUpHandler struct {
	SignUpService *service.SignUpService
}

func (h *SignUpHandler) SignUp(c *gin.Context) {
	var req model.SignUpRequest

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

	err := h.SignUpService.RegisterUser(req)
	if err != nil {
		switch err {
		case repository.ErrEmailAlreadyExists:
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error": gin.H{
					"Message":   constants.MsgEmailAlreadyExists,
					"errorCode": constants.CodeEmailAlreadyExists,
				},
			})
			return
		default:
			// Validation or other user-friendly error -> return 400 with message in the shape frontend expects.
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error": gin.H{
					"Message":   err.Error(),
					"errorCode": constants.CodeInvalidRequest,
				},
			})
			return
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Account created. Please verify your email before logging in.",
		"user_info": gin.H{
			"email": req.Email,
			"role":  req.Role,
		},
	})
}
