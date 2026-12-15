package config

import (
	"testing"
	"time"
)

func setValidEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("HTTP_ADDR", ":8080")
	t.Setenv("GIN_MODE", "release")
	t.Setenv("DB_HOST", "postgres")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "defitracker")
	t.Setenv("DB_USER", "defitracker_app")
	t.Setenv("DB_PASSWORD", "test-password")
	t.Setenv("DB_SSLMODE", "disable")
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("ACCESS_TOKEN_TTL", "10m")
	t.Setenv("REFRESH_TOKEN_TTL", "168h")
}

func TestLoadValidConfig(t *testing.T) {
	setValidEnvironment(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AccessTokenTTL != 10*time.Minute || cfg.RefreshTokenTTL != 7*24*time.Hour {
		t.Fatal("token TTL values were not parsed correctly")
	}
}

func TestLoadRejectsShortJWTSecret(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("JWT_SECRET", "too-short")
	if _, err := Load(); err == nil {
		t.Fatal("short JWT secret was accepted")
	}
}

func TestLoadRejectsInvalidDatabasePort(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("DB_PORT", "70000")
	if _, err := Load(); err == nil {
		t.Fatal("invalid database port was accepted")
	}
}

func TestLoadRejectsExcessiveAccessTokenTTL(t *testing.T) {
	setValidEnvironment(t)
	t.Setenv("ACCESS_TOKEN_TTL", "48h")
	if _, err := Load(); err == nil {
		t.Fatal("excessive access token TTL was accepted")
	}
}
