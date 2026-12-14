package auth

import (
	"context"
	"errors"

	"defitracker/internal/domain"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, userID string) (*domain.User, error)
	CreateAuthEvent(
		ctx context.Context,
		userID *string,
		email string,
		ipAddress string,
		eventType string,
		success bool,
	) error
}
