package config

import (
"fmt"
"os"
"time"
)

type Config struct {
HTTPAddr       string
GinMode        string
DBHost         string
DBPort         string
DBName         string
DBUser         string
DBPassword     string
DBSSLMode      string
JWTSecret      string
AccessTokenTTL time.Duration
RefreshTokenTTL time.Duration
}

func Load() (*Config, error) {
cfg := &Config{
HTTPAddr:   getEnv("HTTP_ADDR", ":8080"),
GinMode:    getEnv("GIN_MODE", "debug"),
DBHost:     getEnv("DB_HOST", "localhost"),
DBPort:     getEnv("DB_PORT", "5432"),
DBName:     getEnv("DB_NAME", "defitracker"),
DBUser:     getEnv("DB_USER", "defitracker_app"),
DBPassword: os.Getenv("DB_PASSWORD"),
DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
JWTSecret:  os.Getenv("JWT_SECRET"),
}

if cfg.DBPassword == "" {
return nil, fmt.Errorf("DB_PASSWORD is required")
}

if len(cfg.JWTSecret) < 32 {
return nil, fmt.Errorf("JWT_SECRET must contain at least 32 characters")
}

var err error

cfg.AccessTokenTTL, err = time.ParseDuration(
getEnv("ACCESS_TOKEN_TTL", "10m"),
)
if err != nil || cfg.AccessTokenTTL <= 0 {
return nil, fmt.Errorf("invalid ACCESS_TOKEN_TTL")
}

cfg.RefreshTokenTTL, err = time.ParseDuration(
getEnv("REFRESH_TOKEN_TTL", "168h"),
)
if err != nil || cfg.RefreshTokenTTL <= 0 {
return nil, fmt.Errorf("invalid REFRESH_TOKEN_TTL")
}

return cfg, nil
}

func getEnv(key, fallback string) string {
if value := os.Getenv(key); value != "" {
return value
}

return fallback
}
