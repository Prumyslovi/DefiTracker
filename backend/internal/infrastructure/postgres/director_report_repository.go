package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	_ "time/tzdata"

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

func (r *DirectorReportRepository) ListMonthlyCompletedTasks(ctx context.Context, month time.Time) ([]reportsapp.MonthlyTask, error) {
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil { return nil, fmt.Errorf("загрузка часового пояса месячного отчёта: %w", err) }
	start := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 1, 0)
	rows, err := r.pool.Query(ctx, `
		WITH completed_cycles AS (
			SELECT c.task_id, c.cycle_number, 'successful'::text AS status, c.completed_at AS finished_at
			FROM task_cycles c
			WHERE c.completed_at >= $1 AND c.completed_at < $2
			  AND EXISTS (
				SELECT 1 FROM task_status_history h
				WHERE h.cycle_id=c.id AND h.new_status='successful'
				  AND h.created_at >= $1 AND h.created_at < $2
			  )
			UNION ALL
			SELECT c.task_id, c.cycle_number, 'testing'::text AS status, c.testing_at AS finished_at
			FROM task_cycles c
			WHERE c.testing_at >= $1 AND c.testing_at < $2
			  AND NOT EXISTS (
				SELECT 1 FROM task_status_history h
				WHERE h.cycle_id=c.id AND h.created_at>c.testing_at AND h.created_at<$2
				  AND h.new_status NOT IN ('testing','successful')
			  )
		), latest_cycle AS (
			SELECT DISTINCT ON (task_id) task_id, cycle_number, status, finished_at
			FROM completed_cycles
			ORDER BY task_id, finished_at DESC, cycle_number DESC
		)
		SELECT t.id::text, t.title, t.description, l.status, l.cycle_number, l.finished_at,
			ARRAY(SELECT a.user_id::text FROM task_assignees a WHERE a.task_id=t.id ORDER BY a.user_id)
		FROM latest_cycle l
		JOIN tasks t ON t.id=l.task_id
		ORDER BY t.title, t.id
	`, start, end)
	if err != nil { return nil, fmt.Errorf("получение выполненных задач за месяц %s: %w", month.Format("2006-01"), err) }
	defer rows.Close()
	items := make([]reportsapp.MonthlyTask, 0)
	for rows.Next() {
		var item reportsapp.MonthlyTask
		if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.Status, &item.CycleNumber, &item.FinishedAt, &item.AssigneeIDs); err != nil { return nil, fmt.Errorf("чтение выполненных задач за месяц: %w", err) }
		items = append(items, item)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("чтение выполненных задач за месяц: %w", err) }
	return items, nil
}

var _ reportsapp.Repository = (*DirectorReportRepository)(nil)
