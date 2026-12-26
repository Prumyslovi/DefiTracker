package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	reportsapp "defitracker/internal/application/reports"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DirectorReportRepository struct {
	pool *pgxpool.Pool
}

func NewDirectorReportRepository(pool *pgxpool.Pool) *DirectorReportRepository {
	return &DirectorReportRepository{pool: pool}
}

func (r *DirectorReportRepository) GetDirectorReport(ctx context.Context, month time.Time) (*reportsapp.DirectorReport, error) {
	result := &reportsapp.DirectorReport{Month: month.Format("2006-01"), Content: ""}
	err := r.pool.QueryRow(ctx, `
		SELECT content, updated_at
		FROM director_reports
		WHERE report_month=$1
	`, month.Format("2006-01-02")).Scan(&result.Content, &result.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, nil
	}
	if err != nil {
		return nil, fmt.Errorf("получение отчёта директора за %s: %w", result.Month, err)
	}
	return result, nil
}

func (r *DirectorReportRepository) SaveDirectorReport(ctx context.Context, month time.Time, content, actorID string) (*reportsapp.DirectorReport, error) {
	result := &reportsapp.DirectorReport{Month: month.Format("2006-01")}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO director_reports(report_month, content, created_by, updated_by)
		VALUES($1, $2, $3, $3)
		ON CONFLICT(report_month) DO UPDATE
		SET content=EXCLUDED.content, updated_by=EXCLUDED.updated_by, updated_at=NOW()
		RETURNING content, updated_at
	`, month.Format("2006-01-02"), content, actorID).Scan(&result.Content, &result.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("сохранение отчёта директора за %s: %w", result.Month, err)
	}
	return result, nil
}

var _ reportsapp.Repository = (*DirectorReportRepository)(nil)
