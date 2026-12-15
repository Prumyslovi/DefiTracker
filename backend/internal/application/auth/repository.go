package auth

import (
	"context"
	"errors"
	"time"

	"defitracker/internal/domain"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrRefreshTokenReuse   = errors.New("refresh token reuse detected")
)

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, userID string) (*domain.User, error)
	CreateAuthEvent(ctx context.Context, userID *string, email, ipAddress, eventType string, success bool) error
	CreateRefreshSession(ctx context.Context, userID, tokenHash, ipAddress string, expiresAt time.Time) error
	RotateRefreshSession(ctx context.Context, oldTokenHash, newTokenHash, ipAddress string, expiresAt time.Time) (*domain.User, error)
	RevokeRefreshSession(ctx context.Context, tokenHash string) error
	RevokeUserRefreshSessions(ctx context.Context, userID string) error
}
