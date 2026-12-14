package postgres

import (
    "context"
    "fmt"
    "net"
    "net/url"
    "time"

    "defitracker/internal/config"
    "github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
    connURL := url.URL{
        Scheme: "postgres",
        User:   url.UserPassword(cfg.DBUser, cfg.DBPassword),
        Host:   net.JoinHostPort(cfg.DBHost, cfg.DBPort),
        Path:   "/" + cfg.DBName,
    }

    query := url.Values{}
    query.Set("sslmode", cfg.DBSSLMode)
    connURL.RawQuery = query.Encode()

    poolConfig, err := pgxpool.ParseConfig(connURL.String())
    if err != nil {
        return nil, fmt.Errorf("parse database config: %w", err)
    }

    poolConfig.MaxConns = 10
    poolConfig.MinConns = 1
    poolConfig.MaxConnLifetime = time.Hour
    poolConfig.MaxConnIdleTime = 30 * time.Minute

    pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
    if err != nil {
        return nil, fmt.Errorf("create database pool: %w", err)
    }

    if err := pool.Ping(ctx); err != nil {
        pool.Close()
        return nil, fmt.Errorf("ping database: %w", err)
    }

    return pool, nil
}
