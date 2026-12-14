package auth

import (
	"context"
	"errors"
	"strings"

	"defitracker/internal/domain"
)

var ErrInvalidCredentials = errors.New("invalid email or password")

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