package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"time"
)

var (
	ErrLoginSessionNotFound = errors.New("login session not found")
	ErrLoginSessionBusy     = errors.New("login session is already processing")
	ErrLoginSessionLimit    = errors.New("login session creation limit exceeded")
)

const (
	loginSessionTTL      = 2 * time.Minute
	loginSessionMax      = 5000
	loginSessionAttempts = 2
	ipSessionWindow      = time.Minute
	ipSessionCreateLimit = 120
)

type loginSession struct {
	email     string
	expiresAt time.Time
	attempts  int
	inFlight  bool
}

type ipWindow struct {
	startedAt time.Time
	count     int
}

// LoginSessions хранит короткоживущие сессии до проверки пароля.
type LoginSessions struct {
	mu       sync.Mutex
	sessions map[[32]byte]*loginSession
	ipCounts map[string]ipWindow
	now      func() time.Time
}

func NewLoginSessions() *LoginSessions {
	return &LoginSessions{
		sessions: make(map[[32]byte]*loginSession),
		ipCounts: make(map[string]ipWindow),
		now:      time.Now,
	}
}

func (m *LoginSessions) Create(email, ipAddress string) (string, time.Duration, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	now := m.now()

	m.mu.Lock()
	defer m.mu.Unlock()
	m.cleanupLocked(now)

	if len(m.sessions) >= loginSessionMax {
		return "", 0, ErrLoginSessionLimit
	}

	if ipAddress != "" {
		window := m.ipCounts[ipAddress]
		if now.Sub(window.startedAt) >= ipSessionWindow {
			window = ipWindow{startedAt: now}
		}
		if window.count >= ipSessionCreateLimit {
			return "", 0, ErrLoginSessionLimit
		}
		window.count++
		m.ipCounts[ipAddress] = window
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", 0, err
	}
	sessionID := base64.RawURLEncoding.EncodeToString(raw)
	key := sha256.Sum256([]byte(sessionID))

	m.sessions[key] = &loginSession{
		email:     email,
		expiresAt: now.Add(loginSessionTTL),
		attempts:  loginSessionAttempts,
	}
	return sessionID, loginSessionTTL, nil
}

func (m *LoginSessions) Begin(sessionID string) (string, error) {
	key := sha256.Sum256([]byte(sessionID))
	now := m.now()

	m.mu.Lock()
	defer m.mu.Unlock()
	m.cleanupLocked(now)

	session, ok := m.sessions[key]
	if !ok {
		return "", ErrLoginSessionNotFound
	}
	if session.inFlight {
		return "", ErrLoginSessionBusy
	}
	session.inFlight = true
	return session.email, nil
}

// Valid повторно проверяет срок действия после ожидания в очереди.
func (m *LoginSessions) Valid(sessionID string) bool {
	key := sha256.Sum256([]byte(sessionID))
	m.mu.Lock()
	defer m.mu.Unlock()

	session, ok := m.sessions[key]
	if !ok {
		return false
	}
	if !m.now().Before(session.expiresAt) {
		delete(m.sessions, key)
		return false
	}
	return session.inFlight
}

// Finish учитывает попытку только после завершённой проверки пароля.
func (m *LoginSessions) Finish(sessionID string, passwordValid bool) (int, bool) {
	key := sha256.Sum256([]byte(sessionID))
	m.mu.Lock()
	defer m.mu.Unlock()

	session, ok := m.sessions[key]
	if !ok {
		return 0, true
	}
	if passwordValid {
		delete(m.sessions, key)
		return 0, true
	}

	session.attempts--
	session.inFlight = false
	if session.attempts <= 0 || !m.now().Before(session.expiresAt) {
		delete(m.sessions, key)
		return 0, true
	}
	return session.attempts, false
}

func (m *LoginSessions) Abort(sessionID string) {
	key := sha256.Sum256([]byte(sessionID))
	m.mu.Lock()
	if session, ok := m.sessions[key]; ok {
		session.inFlight = false
	}
	m.mu.Unlock()
}

func (m *LoginSessions) cleanupLocked(now time.Time) {
	for key, session := range m.sessions {
		if !now.Before(session.expiresAt) && !session.inFlight {
			delete(m.sessions, key)
		}
	}
	for ip, window := range m.ipCounts {
		if now.Sub(window.startedAt) >= ipSessionWindow {
			delete(m.ipCounts, ip)
		}
	}
}
