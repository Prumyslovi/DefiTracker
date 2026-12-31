package users

import (
	"context"

	"defitracker/internal/domain"
)

type Repository interface {
	List(ctx context.Context, search string, limit, offset int) ([]User, error)
	Get(ctx context.Context, id string) (*domain.User, error)
	Create(ctx context.Context, email, passwordHash, firstName, lastName string) (*User, error)
	UpdateProfile(ctx context.Context, id, email, firstName, lastName string, availability, avatar *string) (*User, error)
	UpdateAccess(ctx context.Context, id, role string, active *bool) (*User, error)
	SetPassword(ctx context.Context, id, passwordHash string) error
}

type PasswordHasher func(ctx context.Context, password string) (string, error)
type PasswordChecker func(ctx context.Context, password, passwordHash string) (bool, error)
