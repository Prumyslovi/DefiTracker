package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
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
	refreshTokenTTL time.Duration
}

type LoginResult struct {
	AccessToken  string
	RefreshToken string
	User         *domain.User
	ExpiresIn    int64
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
	accessTokenTTL, refreshTokenTTL time.Duration,
) *Service {
	return &Service{
		users: users,
		tokens: tokens,
		verifyPassword: verifyPassword,
		dummyHash: dummyHash,
		sessions: NewLoginSessions(),
		queue: NewLoginQueue(10, 30, 30*time.Second),
		accessTokenTTL: accessTokenTTL,
		refreshTokenTTL: refreshTokenTTL,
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
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return nil, ErrLoginQueueTimeout
		}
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
		if err := s.recordAuthEventSafely(userID, email, ipAddress, "login", false); err != nil {
			return nil, err
		}
		return &LoginAttemptResult{Remaining: remaining, SessionGone: gone}, ErrInvalidCredentials
	}

	s.sessions.Finish(sessionID, true)
	if err := ctx.Err(); err != nil {
		if auditErr := s.recordAuthEventSafely(userID, email, ipAddress, "login", true); auditErr != nil {
			return nil, auditErr
		}
		return nil, err
	}

	login, err := s.createLoginResult(ctx, user, ipAddress)
	if err != nil {
		return nil, err
	}
	if err := s.recordAuthEventSafely(userID, email, ipAddress, "login", true); err != nil {
		_ = s.users.RevokeRefreshSession(context.Background(), hashRefreshToken(login.RefreshToken))
		return nil, err
	}
	return &LoginAttemptResult{Login: login, SessionGone: true}, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken, ipAddress string) (*LoginResult, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, ErrInvalidRefreshToken
	}

	newToken, err := generateRefreshToken()
	if err != nil {
		return nil, err
	}

	user, err := s.users.RotateRefreshSession(
		ctx,
		hashRefreshToken(refreshToken),
		hashRefreshToken(newToken),
		ipAddress,
		time.Now().Add(s.refreshTokenTTL),
	)
	if err != nil {
		return nil, err
	}

	accessToken, err := s.tokens.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		_ = s.users.RevokeRefreshSession(context.Background(), hashRefreshToken(newToken))
		return nil, err
	}

	if err := s.recordAuthEventSafely(&user.ID, user.Email, ipAddress, "refresh", true); err != nil {
		_ = s.users.RevokeRefreshSession(context.Background(), hashRefreshToken(newToken))
		return nil, err
	}

	return &LoginResult{
		AccessToken: accessToken,
		RefreshToken: newToken,
		User: user,
		ExpiresIn: int64(s.accessTokenTTL.Seconds()),
	}, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if strings.TrimSpace(refreshToken) == "" {
		return nil
	}
	return s.users.RevokeRefreshSession(ctx, hashRefreshToken(refreshToken))
}

func (s *Service) LogoutAll(ctx context.Context, userID string) error {
	if strings.TrimSpace(userID) == "" {
		return ErrUserNotFound
	}
	return s.users.RevokeUserRefreshSessions(ctx, userID)
}

func (s *Service) createLoginResult(ctx context.Context, user *domain.User, ipAddress string) (*LoginResult, error) {
	accessToken, err := s.tokens.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	refreshToken, err := generateRefreshToken()
	if err != nil {
		return nil, err
	}
	if err := s.users.CreateRefreshSession(
		ctx, user.ID, hashRefreshToken(refreshToken), ipAddress, time.Now().Add(s.refreshTokenTTL),
	); err != nil {
		return nil, err
	}
	return &LoginResult{
		AccessToken: accessToken,
		RefreshToken: refreshToken,
		User: user,
		ExpiresIn: int64(s.accessTokenTTL.Seconds()),
	}, nil
}

func generateRefreshToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func hashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (s *Service) recordAuthEventSafely(userID *string, email, ipAddress, eventType string, success bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.users.CreateAuthEvent(ctx, userID, email, ipAddress, eventType, success)
}
