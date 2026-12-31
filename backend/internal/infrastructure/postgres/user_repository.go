package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	authapp "defitracker/internal/application/auth"
	"defitracker/internal/domain"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	const query = `
		SELECT id::text, email, password_hash, first_name, last_name,
			avatar_path, availability, role::text, is_active, created_at, updated_at
		FROM users
		WHERE lower(email) = lower($1)
		LIMIT 1
	`
	user := &domain.User{}
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.FirstName,
		&user.LastName, &user.AvatarPath, &user.Availability, &user.Role, &user.IsActive,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, authapp.ErrUserNotFound
		}
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	return user, nil
}

func (r *UserRepository) FindByID(ctx context.Context, userID string) (*domain.User, error) {
	const query = `
		SELECT id::text, email, password_hash, first_name, last_name,
			avatar_path, availability, role::text, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
		LIMIT 1
	`
	user := &domain.User{}
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.FirstName,
		&user.LastName, &user.AvatarPath, &user.Availability, &user.Role, &user.IsActive,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, authapp.ErrUserNotFound
		}
		return nil, fmt.Errorf("find user by ID: %w", err)
	}
	return user, nil
}

func (r *UserRepository) CreateAuthEvent(
	ctx context.Context, userID *string, email, ipAddress, eventType string, success bool,
) error {
	const query = `
		INSERT INTO auth_events (user_id, email, ip_address, event_type, success)
		VALUES ($1, NULLIF($2, ''), NULLIF($3, '')::inet, $4, $5)
	`
	if _, err := r.pool.Exec(ctx, query, userID, email, ipAddress, eventType, success); err != nil {
		return fmt.Errorf("create auth event: %w", err)
	}
	return nil
}


func (r *UserRepository) CreateRefreshSession(
	ctx context.Context, userID, tokenHash, ipAddress string, expiresAt time.Time,
) error {
	const query = `
		INSERT INTO user_sessions (user_id, refresh_token_hash, ip_address, expires_at)
		VALUES ($1, $2, NULLIF($3, '')::inet, $4)
	`
	if _, err := r.pool.Exec(ctx, query, userID, tokenHash, ipAddress, expiresAt); err != nil {
		return fmt.Errorf("create refresh session: %w", err)
	}
	return nil
}

func (r *UserRepository) RotateRefreshSession(
	ctx context.Context, oldTokenHash, newTokenHash, ipAddress string, expiresAt time.Time,
) (*domain.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin refresh rotation: %w", err)
	}
	defer tx.Rollback(ctx)

	var sessionID, userID, familyID string
	var oldExpiresAt time.Time
	var revokedAt *time.Time
	err = tx.QueryRow(ctx, `
		SELECT id::text, user_id::text, token_family_id::text, expires_at, revoked_at
		FROM user_sessions
		WHERE refresh_token_hash = $1
		FOR UPDATE
	`, oldTokenHash).Scan(&sessionID, &userID, &familyID, &oldExpiresAt, &revokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, authapp.ErrInvalidRefreshToken
	}
	if err != nil {
		return nil, fmt.Errorf("find refresh session: %w", err)
	}

	if revokedAt != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE user_sessions
			SET revoked_at = COALESCE(revoked_at, NOW())
			WHERE token_family_id = $1
		`, familyID); err != nil {
			return nil, fmt.Errorf("revoke reused refresh-token family: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, fmt.Errorf("commit refresh-token reuse response: %w", err)
		}
		return nil, authapp.ErrRefreshTokenReuse
	}

	if !oldExpiresAt.After(time.Now()) {
		if _, err := tx.Exec(ctx, `UPDATE user_sessions SET revoked_at = NOW() WHERE id = $1`, sessionID); err != nil {
			return nil, fmt.Errorf("revoke expired refresh session: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, fmt.Errorf("commit expired refresh session: %w", err)
		}
		return nil, authapp.ErrInvalidRefreshToken
	}

	user := &domain.User{}
	err = tx.QueryRow(ctx, `
		SELECT id::text, email, password_hash, first_name, last_name,
			avatar_path, availability, role::text, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, userID).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.FirstName,
		&user.LastName, &user.AvatarPath, &user.Availability, &user.Role, &user.IsActive,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("load user for refresh rotation: %w", err)
	}
	if errors.Is(err, pgx.ErrNoRows) || !user.IsActive {
		if _, revokeErr := tx.Exec(ctx, `
			UPDATE user_sessions SET revoked_at = COALESCE(revoked_at, NOW())
			WHERE token_family_id = $1
		`, familyID); revokeErr != nil {
			return nil, fmt.Errorf("revoke sessions for inactive account: %w", revokeErr)
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, fmt.Errorf("commit inactive-account session revocation: %w", err)
		}
		return nil, authapp.ErrInvalidRefreshToken
	}

	if _, err := tx.Exec(ctx, `
		UPDATE user_sessions SET revoked_at = NOW(), last_used_at = NOW()
		WHERE id = $1
	`, sessionID); err != nil {
		return nil, fmt.Errorf("rotate old refresh session: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_sessions (user_id, refresh_token_hash, token_family_id, ip_address, expires_at)
		VALUES ($1, $2, $3, NULLIF($4, '')::inet, $5)
	`, userID, newTokenHash, familyID, ipAddress, expiresAt); err != nil {
		return nil, fmt.Errorf("create rotated refresh session: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit refresh rotation: %w", err)
	}
	return user, nil
}

func (r *UserRepository) RevokeRefreshSession(ctx context.Context, tokenHash string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE user_sessions
		SET revoked_at = COALESCE(revoked_at, NOW())
		WHERE refresh_token_hash = $1
	`, tokenHash)
	if err != nil {
		return fmt.Errorf("revoke refresh session: %w", err)
	}
	return nil
}

func (r *UserRepository) RevokeUserRefreshSessions(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE user_sessions
		SET revoked_at = COALESCE(revoked_at, NOW())
		WHERE user_id = $1 AND revoked_at IS NULL
	`, userID)
	if err != nil {
		return fmt.Errorf("revoke user refresh sessions: %w", err)
	}
	return nil
}

var _ authapp.UserRepository = (*UserRepository)(nil)
