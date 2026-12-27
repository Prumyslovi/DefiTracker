package reports

import (
	"context"
	"time"
)

type Repository interface {
	GetDirectorReport(ctx context.Context, month time.Time) (*DirectorReport, error)
	SaveDirectorReport(ctx context.Context, month time.Time, content, actorID string) (*DirectorReport, error)
	ListMonthlyCompletedTasks(ctx context.Context, month time.Time) ([]MonthlyTask, error)
}
