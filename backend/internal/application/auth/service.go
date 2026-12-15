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
	ErrSessionExpired     = errors.New("login session expired")
)

type TokenIssuer interface {
	GenerateAccessToken(userID, role string) (string, error)
}

type PasswordVerifier func(ctx context.Context, password, passwordHash string) (bool, error)

type Service struct {
	users          UserRepository
	tokens         TokenIssuer
	verifyPassword PasswordVerifier
	dummyHash      string
	sessions       *LoginSessions
	queue          *LoginQueue
	accessTokenTTL time.Duration
}

type LoginResult struct {
	AccessToken string
	User        *domain.User
	ExpiresIn   int64
}

type LoginAttemptResult struct {
	Login       *LoginResult
	Remaining   int
	SessionGone bool
}

func NewService(
	users UserRepository,
	tokens TokenIssuer,
	verifyPassword PasswordVerifier,
	dummyHash string,
	accessTokenTTL time.Duration,
) *Service {
	return &Service{
		users:          users,
		tokens:         tokens,
		verifyPassword: verifyPassword,
		dummyHash:      dummyHash,
		sessions:       NewLoginSessions(),
		queue:          NewLoginQueue(10, 30, 30*time.Second),
		accessTokenTTL: accessTokenTTL,
	}
}

func (s *Service) CreateLoginSession(email, ipAddress string) (string, time.Duration, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return "", 0, ErrInvalidCredentials
	}
	return s.sessions.Create(email, ipAddress)
}

func (s *Service) Login(
	ctx context.Context,
	sessionID, password, ipAddress string,
) (*LoginAttemptResult, error) {
	if strings.TrimSpace(sessionID) == "" || password == "" {
		return nil, ErrLoginSessionNotFound
	}

	verificationCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	email, err := s.sessions.Begin(sessionID)
	if err != nil {
		return nil, err
	}

	release, err := s.queue.Acquire(verificationCtx)
	if err != nil {
		s.sessions.Abort(sessionID)
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return nil, ErrLoginQueueTimeout
		}
		return nil, err
	}
	defer release()

	if err := verificationCtx.Err(); err != nil {
		s.sessions.Abort(sessionID)
		return nil, err
	}
	if !s.sessions.Valid(sessionID) {
		return nil, ErrSessionExpired
	}

	user, findErr := s.users.FindByEmail(verificationCtx, email)
	if findErr != nil && !errors.Is(findErr, ErrUserNotFound) {
		s.sessions.Abort(sessionID)
		return nil, findErr
	}
	if err := verificationCtx.Err(); err != nil {
		s.sessions.Abort(sessionID)
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return nil, ErrLoginQueueTimeout
		}
		return nil, err
	}

	var userID *string
	hash := s.dummyHash
	eligible := false
	if findErr == nil {
		userID = &user.ID
		if user.IsActive {
			hash = user.PasswordHash
			eligible = true
		}
	}

	valid, err := s.verifyPassword(verificationCtx, password, hash)
	if err != nil {
		s.sessions.Abort(sessionID)
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return nil, ErrLoginQueueTimeout
		}
		return nil, err
	}
	if err := verificationCtx.Err(); err != nil {
		s.sessions.Abort(sessionID)
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return nil, ErrLoginQueueTimeout
		}
		return nil, err
	}

	if !eligible || !valid {
		remaining, gone := s.sessions.Finish(sessionID, false)
		if err := s.recordAuthEventSafely(userID, email, ipAddress, false); err != nil {
			return nil, err
		}
		return &LoginAttemptResult{Remaining: remaining, SessionGone: gone}, ErrInvalidCredentials
	}

	// Успешная проверка уничтожает временную сессию, даже если клиент уже отключился.
	s.sessions.Finish(sessionID, true)
	if err := ctx.Err(); err != nil {
		if auditErr := s.recordAuthEventSafely(userID, email, ipAddress, true); auditErr != nil {
			return nil, auditErr
		}
		return nil, err
	}

	accessToken, err := s.tokens.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	if err := s.recordAuthEventSafely(userID, email, ipAddress, true); err != nil {
		return nil, err
	}

	return &LoginAttemptResult{
		Login: &LoginResult{
			AccessToken: accessToken,
			User:        user,
			ExpiresIn:   int64(s.accessTokenTTL.Seconds()),
		},
		SessionGone: true,
	}, nil
}

func (s *Service) recordAuthEvent(
	ctx context.Context,
	userID *string,
	email, ipAddress string,
	success bool,
) error {
	return s.users.CreateAuthEvent(ctx, userID, email, ipAddress, "login", success)
}

func (s *Service) recordAuthEventSafely(userID *string, email, ipAddress string, success bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.recordAuthEvent(ctx, userID, email, ipAddress, success)
}
