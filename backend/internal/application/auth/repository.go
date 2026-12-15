package auth

import (
	"context"
	"errors"
	"time"

	"defitracker/internal/domain"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, userID string) (*domain.User, error)

	CountRecentFailedAuthEvents(
		ctx context.Context,
		email string,
		ipAddress string,
		emailSince time.Time,
		ipSince time.Time,
	) (int, int, error)

	CreateAuthEvent(
		ctx context.Context,
		userID *string,
		email string,
		ipAddress string,
		eventType string,
		success bool,
	) error
}
