package http

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	authapp "defitracker/internal/application/auth"
)

type AuthHandler struct {
	service *authapp.Service
}

func NewAuthHandler(service *authapp.Service) *AuthHandler {
	return &AuthHandler{service: service}
}

type CreateLoginSessionRequest struct {
	Email string `json:"email" binding:"required,email,max=254"`
}

type LoginRequest struct {
	SessionID string `json:"session_id" binding:"required,min=40,max=64"`
	Password  string `json:"password" binding:"required,min=12,max=128"`
}

func (h *AuthHandler) CreateLoginSession(c *gin.Context) {
	var request CreateLoginSessionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	sessionID, ttl, err := h.service.CreateLoginSession(request.Email, c.ClientIP())
	if err != nil {
		h.writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"session_id": sessionID,
		"expires_in": int64(ttl.Seconds()),
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var request LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	result, err := h.service.Login(
		c.Request.Context(), request.SessionID, request.Password, c.ClientIP(),
	)
	if err != nil {
		if errors.Is(err, authapp.ErrInvalidCredentials) {
			response := gin.H{"error": "invalid email or password"}
			if result != nil {
				response["attempts_remaining"] = result.Remaining
				response["session_expired"] = result.SessionGone
			}
			c.JSON(http.StatusUnauthorized, response)
			return
		}
		h.writeAuthError(c, err)
		return
	}

	c.JSON(http.StatusOK, loginResponse(result.Login))
}

func loginResponse(result *authapp.LoginResult) gin.H {
	return gin.H{
		"access_token": result.AccessToken,
		"token_type": "Bearer",
		"expires_in": result.ExpiresIn,
		"user": gin.H{
			"id": result.User.ID,
			"email": result.User.Email,
			"first_name": result.User.FirstName,
			"last_name": result.User.LastName,
			"avatar": result.User.AvatarPath,
			"role": result.User.Role,
		},
	}
}

func (h *AuthHandler) writeAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, authapp.ErrLoginSessionNotFound), errors.Is(err, authapp.ErrSessionExpired):
		c.JSON(http.StatusGone, gin.H{"error": "login session expired"})
	case errors.Is(err, authapp.ErrLoginSessionBusy):
		c.JSON(http.StatusConflict, gin.H{"error": "login session is already processing"})
	case errors.Is(err, authapp.ErrLoginQueueFull), errors.Is(err, authapp.ErrLoginSessionLimit), errors.Is(err, authapp.ErrLoginRateLimited):
		c.Header("Retry-After", "30")
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "authentication temporarily limited"})
	case errors.Is(err, authapp.ErrLoginQueueTimeout):
		c.Header("Retry-After", "5")
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "authentication queue timeout"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "authentication failed"})
	}
}

func (h *AuthHandler) CurrentUser(c *gin.Context) {
	userID := c.GetString("user_id")
	role := c.GetString("user_role")
	if strings.TrimSpace(userID) == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": userID, "role": role})
}
