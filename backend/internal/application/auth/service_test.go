package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"defitracker/internal/domain"
)

type mockUserRepository struct {
	user                *domain.User
	findErr             error
	authEvents          int
	lastSuccess         bool
	failedEmailAttempts int
	failedIPAttempts    int
}

func (m *mockUserRepository) CountRecentFailedAuthEvents(
	ctx context.Context,
	email string,
	ipAddress string,
	emailSince time.Time,
	ipSince time.Time,
) (int, int, error) {
	return m.failedEmailAttempts, m.failedIPAttempts, nil
}

func (m *mockUserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	return m.user, m.findErr
}

func (m *mockUserRepository) FindByID(
	ctx context.Context,
	userID string,
) (*domain.User, error) {
	if m.user == nil || m.user.ID != userID {
		return nil, ErrUserNotFound
	}

	return m.user, nil
}

func (m *mockUserRepository) CreateAuthEvent(
	ctx context.Context,
	userID *string,
	email string,
	ipAddress string,
	eventType string,
	success bool,
) error {
	m.authEvents++
	m.lastSuccess = success
	return nil
}

type mockTokenIssuer struct {
	token string
	err   error
}

func (m *mockTokenIssuer) GenerateAccessToken(
	userID string,
	role string,
) (string, error) {
	return m.token, m.err
}

func TestLoginSuccess(t *testing.T) {
	user := &domain.User{
		ID:           "user-123",
		Email:        "admin@example.com",
		PasswordHash: "password-hash",
		Role:         "admin",
		IsActive:     true,
	}

	repository := &mockUserRepository{user: user}
	tokens := &mockTokenIssuer{token: "test-access-token"}

	service := NewService(
		repository,
		tokens,
		func(password, hash string) (bool, error) {
			return password == "correct-password" && hash == "password-hash", nil
		},
	)

	result, err := service.Login(
		context.Background(),
		"ADMIN@example.com",
		"correct-password",
		"127.0.0.1",
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.AccessToken != "test-access-token" {
		t.Fatalf("unexpected token: %s", result.AccessToken)
	}

	if result.User.ID != user.ID {
		t.Fatalf("unexpected user ID: %s", result.User.ID)
	}

	if repository.authEvents != 1 || !repository.lastSuccess {
		t.Fatal("successful login event was not recorded")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	user := &domain.User{
		ID:           "user-123",
		Email:        "user@example.com",
		PasswordHash: "password-hash",
		Role:         "user",
		IsActive:     true,
	}

	repository := &mockUserRepository{user: user}

	service := NewService(
		repository,
		&mockTokenIssuer{token: "test-token"},
		func(password, hash string) (bool, error) {
			return false, nil
		},
	)

	_, err := service.Login(
		context.Background(),
		"user@example.com",
		"wrong-password",
		"127.0.0.1",
	)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	if repository.authEvents != 1 || repository.lastSuccess {
		t.Fatal("failed login event was not recorded")
	}
}

func TestLoginInactiveUser(t *testing.T) {
	user := &domain.User{
		ID:       "user-123",
		Email:    "blocked@example.com",
		Role:     "user",
		IsActive: false,
	}

	repository := &mockUserRepository{user: user}

	service := NewService(
		repository,
		&mockTokenIssuer{token: "test-token"},
		func(password, hash string) (bool, error) {
			return true, nil
		},
	)

	_, err := service.Login(
		context.Background(),
		"blocked@example.com",
		"correct-password",
		"127.0.0.1",
	)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	if repository.authEvents != 1 || repository.lastSuccess {
		t.Fatal("blocked login event was not recorded")
	}
}

func TestLoginUnknownUser(t *testing.T) {
	repository := &mockUserRepository{
		findErr: ErrUserNotFound,
	}

	service := NewService(
		repository,
		&mockTokenIssuer{token: "test-token"},
		func(password, hash string) (bool, error) {
			return true, nil
		},
	)

	_, err := service.Login(
		context.Background(),
		"unknown@example.com",
		"correct-password",
		"127.0.0.1",
	)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	if repository.authEvents != 1 || repository.lastSuccess {
		t.Fatal("unknown user login event was not recorded")
	}
}

func TestLoginEmptyCredentials(t *testing.T) {
	repository := &mockUserRepository{}

	service := NewService(
		repository,
		&mockTokenIssuer{},
		func(password, hash string) (bool, error) {
			return true, nil
		},
	)

	_, err := service.Login(
		context.Background(),
		"",
		"",
		"127.0.0.1",
	)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	if repository.authEvents != 0 {
		t.Fatal("empty credentials should not reach repository")
	}
}

func TestLoginTokenGenerationFailure(t *testing.T) {
	user := &domain.User{
		ID:           "user-123",
		Email:        "user@example.com",
		PasswordHash: "password-hash",
		Role:         "user",
		IsActive:     true,
	}

	repository := &mockUserRepository{user: user}

	service := NewService(
		repository,
		&mockTokenIssuer{
			err: errors.New("token generation failed"),
		},
		func(password, hash string) (bool, error) {
			return true, nil
		},
	)

	_, err := service.Login(
		context.Background(),
		"user@example.com",
		"correct-password",
		"127.0.0.1",
	)

	if err == nil {
		t.Fatal("expected token generation error")
	}

	if repository.authEvents != 0 {
		t.Fatal("successful login event should not be recorded")
	}
}

func TestLoginRateLimit(t *testing.T) {
	repository := &mockUserRepository{
		failedEmailAttempts: 5,
	}

	passwordChecked := false

	service := NewService(
		repository,
		&mockTokenIssuer{token: "test-token"},
		func(password, hash string) (bool, error) {
			passwordChecked = true
			return true, nil
		},
	)

	_, err := service.Login(
		context.Background(),
		"user@example.com",
		"correct-password",
		"127.0.0.1",
	)

	if !errors.Is(err, ErrLoginRateLimited) {
		t.Fatalf("expected ErrLoginRateLimited, got %v", err)
	}

	if passwordChecked {
		t.Fatal("password verification should not run when rate limited")
	}
}
