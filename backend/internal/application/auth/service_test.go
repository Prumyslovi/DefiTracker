package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"defitracker/internal/domain"
)

type mockUserRepository struct {
	user        *domain.User
	findErr     error
	authEvents  int
	lastSuccess bool
}

func (m *mockUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return m.user, m.findErr
}
func (m *mockUserRepository) FindByID(ctx context.Context, userID string) (*domain.User, error) {
	if m.user == nil || m.user.ID != userID {
		return nil, ErrUserNotFound
	}
	return m.user, nil
}
func (m *mockUserRepository) CreateAuthEvent(ctx context.Context, userID *string, email, ipAddress, eventType string, success bool) error {
	m.authEvents++
	m.lastSuccess = success
	return nil
}


func (m *mockUserRepository) CreateRefreshSession(ctx context.Context, userID, tokenHash, ipAddress string, expiresAt time.Time) error {
	return nil
}
func (m *mockUserRepository) RotateRefreshSession(ctx context.Context, oldTokenHash, newTokenHash, ipAddress string, expiresAt time.Time) (*domain.User, error) {
	if m.user == nil || !m.user.IsActive {
		return nil, ErrInvalidRefreshToken
	}
	return m.user, nil
}
func (m *mockUserRepository) RevokeRefreshSession(ctx context.Context, tokenHash string) error {
	return nil
}
func (m *mockUserRepository) RevokeUserRefreshSessions(ctx context.Context, userID string) error {
	return nil
}

type mockTokenIssuer struct {
	token string
	err   error
}

func (m *mockTokenIssuer) GenerateAccessToken(userID, role string) (string, error) {
	return m.token, m.err
}

func newTestService(repo *mockUserRepository, verify PasswordVerifier) *Service {
	return NewService(repo, &mockTokenIssuer{token: "test-token"}, verify, "dummy-hash", 10*time.Minute, 7*24*time.Hour)
}

func TestLoginSessionSuccess(t *testing.T) {
	user := &domain.User{ID: "u1", Email: "user@example.com", PasswordHash: "real-hash", Role: "user", IsActive: true}
	repo := &mockUserRepository{user: user}
	service := newTestService(repo, func(ctx context.Context, password, hash string) (bool, error) {
		return password == "correct-password" && hash == "real-hash", nil
	})
	id, _, err := service.CreateLoginSession(user.Email, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.Login(context.Background(), id, "correct-password", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if result.Login == nil || result.Login.AccessToken != "test-token" {
		t.Fatal("access token was not returned")
	}
	if repo.authEvents != 1 || !repo.lastSuccess {
		t.Fatal("successful login audit event missing")
	}
}

func TestLoginWrongPasswordConsumesTwoAttempts(t *testing.T) {
	user := &domain.User{ID: "u1", Email: "user@example.com", PasswordHash: "real-hash", Role: "user", IsActive: true}
	repo := &mockUserRepository{user: user}
	service := newTestService(repo, func(ctx context.Context, password, hash string) (bool, error) { return false, nil })
	id, _, err := service.CreateLoginSession(user.Email, "")
	if err != nil {
		t.Fatal(err)
	}

	first, err := service.Login(context.Background(), id, "wrong-password", "")
	if !errors.Is(err, ErrInvalidCredentials) || first.Remaining != 1 || first.SessionGone {
		t.Fatalf("unexpected first failure: %#v %v", first, err)
	}
	second, err := service.Login(context.Background(), id, "wrong-password", "")
	if !errors.Is(err, ErrInvalidCredentials) || second.Remaining != 0 || !second.SessionGone {
		t.Fatalf("unexpected second failure: %#v %v", second, err)
	}
}

func TestUnknownUserUsesDummyHash(t *testing.T) {
	repo := &mockUserRepository{findErr: ErrUserNotFound}
	checked := ""
	service := newTestService(repo, func(ctx context.Context, password, hash string) (bool, error) {
		checked = hash
		return false, nil
	})
	id, _, err := service.CreateLoginSession("missing@example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.Login(context.Background(), id, "wrong-password", "")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got %v", err)
	}
	if checked != "dummy-hash" {
		t.Fatalf("dummy hash was not used: %q", checked)
	}
	if repo.authEvents != 1 {
		t.Fatal("unknown-user event missing")
	}
}

func TestQueueCancellationDoesNotConsumeAttempt(t *testing.T) {
	service := newTestService(&mockUserRepository{}, func(ctx context.Context, password, hash string) (bool, error) { return false, nil })
	service.queue = NewLoginQueue(1, 1, time.Second)
	release, err := service.queue.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	id, _, err := service.CreateLoginSession("user@example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = service.Login(ctx, id, "wrong-password", "")
	if err == nil {
		t.Fatal("expected cancellation")
	}
	release()
	if _, err := service.sessions.Begin(id); err != nil {
		t.Fatalf("attempt was consumed on cancellation: %v", err)
	}
}

func TestRefreshRotatesSessionAndReturnsNewTokens(t *testing.T) {
	user := &domain.User{ID: "u1", Email: "user@example.com", Role: "user", IsActive: true}
	repo := &mockUserRepository{user: user}
	service := newTestService(repo, func(ctx context.Context, password, hash string) (bool, error) { return true, nil })

	result, err := service.Refresh(context.Background(), "old-refresh-token", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if result.AccessToken == "" || result.RefreshToken == "" {
		t.Fatal("refresh must return both access and rotated refresh tokens")
	}
	if repo.authEvents != 1 || !repo.lastSuccess {
		t.Fatal("refresh audit event missing")
	}
}

func TestLogoutAcceptsEmptyRefreshToken(t *testing.T) {
	service := newTestService(&mockUserRepository{}, func(ctx context.Context, password, hash string) (bool, error) { return false, nil })
	if err := service.Logout(context.Background(), ""); err != nil {
		t.Fatalf("empty logout should be idempotent: %v", err)
	}
}
