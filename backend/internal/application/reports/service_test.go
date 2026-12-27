package reports

import (
	"context"
	"testing"
	"time"
)

type fakeRepository struct {
	month time.Time
	monthlyMonth time.Time
	content string
	actorID string
}

func (r *fakeRepository) GetDirectorReport(_ context.Context, month time.Time) (*DirectorReport, error) {
	r.month = month
	return &DirectorReport{Month: month.Format("2006-01")}, nil
}

func (r *fakeRepository) ListMonthlyCompletedTasks(_ context.Context, month time.Time) ([]MonthlyTask, error) {
	r.monthlyMonth = month
	return []MonthlyTask{}, nil
}

func (r *fakeRepository) SaveDirectorReport(_ context.Context, month time.Time, content, actorID string) (*DirectorReport, error) {
	r.month, r.content, r.actorID = month, content, actorID
	return &DirectorReport{Month: month.Format("2006-01"), Content: content}, nil
}

func TestGetValidatesExactMonth(t *testing.T) {
	repo := &fakeRepository{}
	result, err := NewService(repo).Get(context.Background(), "2026-12")
	if err != nil || result.Month != "2026-12" {
		t.Fatalf("valid month rejected: result=%+v err=%v", result, err)
	}
	for _, month := range []string{"2026-1", "2026-13", "2026-12-01", "0000-01", "abc"} {
		if _, err := NewService(repo).Get(context.Background(), month); err != ErrInvalidInput {
			t.Fatalf("month %q must be rejected, got %v", month, err)
		}
	}
}

func TestMonthlyTasksValidatesExactMonth(t *testing.T) {
	repo := &fakeRepository{}
	result, err := NewService(repo).MonthlyTasks(context.Background(), "2026-12")
	if err != nil || result == nil || repo.monthlyMonth.Format("2006-01") != "2026-12" {
		t.Fatalf("valid month rejected: result=%+v err=%v month=%s", result, err, repo.monthlyMonth.Format("2006-01"))
	}
	if _, err := NewService(repo).MonthlyTasks(context.Background(), "2026-13"); err != ErrInvalidInput {
		t.Fatalf("invalid month must be rejected, got %v", err)
	}
}

func TestSaveValidatesAuthorAndContent(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)
	const actor = "123e4567-e89b-12d3-a456-426614174000"
	if _, err := service.Save(context.Background(), "2026-12", "Отчёт", actor); err != nil {
		t.Fatalf("valid report rejected: %v", err)
	}
	if repo.content != "Отчёт" || repo.actorID != actor || repo.month.Format("2006-01") != "2026-12" {
		t.Fatalf("report was not passed to repository: %+v", repo)
	}
	if _, err := service.Save(context.Background(), "2026-12", "x", "invalid"); err != ErrInvalidInput {
		t.Fatalf("invalid author must be rejected, got %v", err)
	}
	if _, err := service.Save(context.Background(), "2026-13", "x", actor); err != ErrInvalidInput {
		t.Fatalf("invalid month must be rejected, got %v", err)
	}
	if _, err := service.Save(context.Background(), "2026-12", "bad\x00text", actor); err != ErrInvalidInput {
		t.Fatalf("NUL character must be rejected, got %v", err)
	}
}

func TestSaveRejectsContentOverLimit(t *testing.T) {
	service := NewService(&fakeRepository{})
	actor := "123e4567-e89b-12d3-a456-426614174000"
	content := make([]rune, MaxDirectorReportCharacters+1)
	for i := range content {
		content[i] = 'я'
	}
	if _, err := service.Save(context.Background(), "2026-12", string(content), actor); err != ErrContentTooLarge {
		t.Fatalf("oversized content must be rejected by character count, got %v", err)
	}
}
