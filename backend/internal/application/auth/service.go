package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"defitracker/internal/domain"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrLoginRateLimited   = errors.New("login rate limit exceeded")
)

const (
	maxFailedAttemptsPerEmail = 5
	maxFailedAttemptsPerIP    = 10

	emailAttemptWindow = 15 * time.Minute
	ipAttemptWindow    = time.Minute
)

type TokenIssuer interface {
	GenerateAccessToken(userID, role string) (string, error)
}

type PasswordVerifier func(password, passwordHash string) (bool, error)

type Service struct {
	users          UserRepository
	tokens         TokenIssuer
	verifyPassword PasswordVerifier
}

type LoginResult struct {
	AccessToken string
	User        *domain.User
}

func NewService(
	users UserRepository,
	tokens TokenIssuer,
	verifyPassword PasswordVerifier,
) *Service {
	return &Service{
		users:          users,
		tokens:         tokens,
		verifyPassword: verifyPassword,
	}
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
	ipAddress string,
) (*LoginResult, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	if email == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	now := time.Now()

	emailAttempts, ipAttempts, err := s.users.CountRecentFailedAuthEvents(
		ctx,
		email,
		ipAddress,
		now.Add(-emailAttemptWindow),
		now.Add(-ipAttemptWindow),
	)
	if err != nil {
		return nil, err
	}

	if emailAttempts >= maxFailedAttemptsPerEmail ||
		ipAttempts >= maxFailedAttemptsPerIP {
		return nil, ErrLoginRateLimited
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			if auditErr := s.users.CreateAuthEvent(
				ctx, nil, email, ipAddress, "login", false,
			); auditErr != nil {
				return nil, auditErr
			}

			return nil, ErrInvalidCredentials
		}

		return nil, err
	}

	if !user.IsActive {
		if err := s.users.CreateAuthEvent(
			ctx, &user.ID, email, ipAddress, "login", false,
		); err != nil {
			return nil, err
		}

		return nil, ErrInvalidCredentials
	}

	passwordValid, err := s.verifyPassword(password, user.PasswordHash)
	if err != nil {
		return nil, err
	}

	if !passwordValid {
		if err := s.users.CreateAuthEvent(
			ctx, &user.ID, email, ipAddress, "login", false,
		); err != nil {
			return nil, err
		}

		return nil, ErrInvalidCredentials
	}

	accessToken, err := s.tokens.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	if err := s.users.CreateAuthEvent(
		ctx, &user.ID, email, ipAddress, "login", true,
	); err != nil {
		return nil, err
	}

	return &LoginResult{
		AccessToken: accessToken,
		User:        user,
	}, nil
}
