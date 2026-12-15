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
	return &UserRepository{
		pool: pool,
	}
}

func (r *UserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	const query = `
		SELECT
			id::text,
			email,
			password_hash,
			first_name,
			last_name,
			avatar_path,
			role::text,
			is_active,
			created_at,
			updated_at
		FROM users
		WHERE lower(email) = lower($1)
		LIMIT 1
	`

	user := &domain.User{}

	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.AvatarPath,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, authapp.ErrUserNotFound
		}

		return nil, fmt.Errorf("find user by email: %w", err)
	}

	return user, nil
}

func (r *UserRepository) FindByID(
	ctx context.Context,
	userID string,
) (*domain.User, error) {
	const query = `
		SELECT
			id::text,
			email,
			password_hash,
			first_name,
			last_name,
			avatar_path,
			role::text,
			is_active,
			created_at,
			updated_at
		FROM users
		WHERE id = $1
		LIMIT 1
	`

	user := &domain.User{}

	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.AvatarPath,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, authapp.ErrUserNotFound
		}

		return nil, fmt.Errorf("find user by ID: %w", err)
	}

	return user, nil
}

func (r *UserRepository) CountRecentFailedAuthEvents(
	ctx context.Context,
	email string,
	ipAddress string,
	emailSince time.Time,
	ipSince time.Time,
) (int, int, error) {
	const query = `
		SELECT
			COUNT(*) FILTER (
				WHERE lower(email) = lower($1)
				AND created_at >= $3
			),
			COUNT(*) FILTER (
				WHERE ip_address = NULLIF($2, '')::inet
				AND created_at >= $4
			)
		FROM auth_events
		WHERE success = FALSE
			AND event_type = 'login'
			AND (
				(
					lower(email) = lower($1)
					AND created_at >= $3
				)
				OR
				(
					ip_address = NULLIF($2, '')::inet
					AND created_at >= $4
				)
			)
	`

	var emailAttempts int
	var ipAttempts int

	err := r.pool.QueryRow(
		ctx,
		query,
		email,
		ipAddress,
		emailSince,
		ipSince,
	).Scan(&emailAttempts, &ipAttempts)

	if err != nil {
		return 0, 0, fmt.Errorf("count failed auth events: %w", err)
	}

	return emailAttempts, ipAttempts, nil
}

func (r *UserRepository) CreateAuthEvent(
	ctx context.Context,
	userID *string,
	email string,
	ipAddress string,
	eventType string,
	success bool,
) error {
	const query = `
		INSERT INTO auth_events (
			user_id,
			email,
			ip_address,
			event_type,
			success
		)
		VALUES (
			$1,
			NULLIF($2, ''),
			NULLIF($3, '')::inet,
			$4,
			$5
		)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		userID,
		email,
		ipAddress,
		eventType,
		success,
	)

	if err != nil {
		return fmt.Errorf("create auth event: %w", err)
	}

	return nil
}

var _ authapp.UserRepository = (*UserRepository)(nil)
