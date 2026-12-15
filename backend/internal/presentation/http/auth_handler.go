package http

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	authapp "defitracker/internal/application/auth"
	"defitracker/internal/infrastructure/security"
)

type AuthHandler struct {
	service *authapp.Service
}

func NewAuthHandler(service *authapp.Service) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,min=12,max=128"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var request LoginRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request",
		})
		return
	}

	result, err := h.service.Login(
		c.Request.Context(),
		request.Email,
		request.Password,
		c.ClientIP(),
	)

	if err != nil {
		switch {
		case errors.Is(err, authapp.ErrInvalidCredentials):
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid email or password",
			})

		case errors.Is(err, authapp.ErrLoginRateLimited):
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "too many login attempts",
			})

		case errors.Is(err, security.ErrPasswordVerificationBusy):
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "authentication temporarily unavailable",
			})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "authentication failed",
			})
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": result.AccessToken,
		"token_type":   "Bearer",
		"expires_in":   600,
		"user": gin.H{
			"id":         result.User.ID,
			"email":      result.User.Email,
			"first_name": result.User.FirstName,
			"last_name":  result.User.LastName,
			"avatar":     result.User.AvatarPath,
			"role":       result.User.Role,
		},
	})
}

func (h *AuthHandler) CurrentUser(c *gin.Context) {
	userID := c.GetString("user_id")
	role := c.GetString("user_role")

	if strings.TrimSpace(userID) == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":   userID,
		"role": role,
	})
}
