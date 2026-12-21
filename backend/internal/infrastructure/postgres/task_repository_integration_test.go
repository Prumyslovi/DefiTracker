package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	taskapp "defitracker/internal/application/tasks"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestTaskLifecyclePostgres(t *testing.T) {
	appPool := openIntegrationAppPool(t)
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" { t.Skip("TEST_DATABASE_URL is not set") }

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil { t.Fatal(err) }
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil { t.Fatal(err) }

	createUser := func() string {
		var id string
		err := pool.QueryRow(ctx, `
			INSERT INTO users(email,password_hash,first_name,last_name,role,is_active)
			VALUES('task-it-'||gen_random_uuid()::text||'@example.test','integration-test-hash','Integration','User','user',TRUE)
			RETURNING id::text
		`).Scan(&id)
		if err != nil { t.Fatalf("create test user: %v", err) }
		return id
	}
	creator := createUser()
	assignee := createUser()
	teammate := createUser()
	repo := NewTaskRepository(appPool)

	startDate, _ := time.Parse("2006-01-02", "2026-12-11")
	dueDate, _ := time.Parse("2006-01-02", "2026-12-25")
	task, err := repo.Create(ctx, creator, taskapp.CreateInput{
		Title: "Проверка жизненного цикла",
		Description: "Интеграционный тест",
		Priority: "normal",
		PlannedStartDate: &startDate,
		PlannedDueDate: &dueDate,
		AssigneeIDs: []string{assignee},
	})
	if err != nil { t.Fatalf("create task: %v", err) }

	// Любой активный участник команды видит задачу и её детали.
	visible, err := repo.Get(ctx, teammate, false, task.ID)
	if err != nil || visible.ID != task.ID {
		t.Fatalf("unassigned teammate must see task: task=%v err=%v", visible, err)
	}
	page, err := repo.List(ctx, teammate, false, taskapp.Filter{Limit: 25})
	if err != nil || len(page.Items) == 0 {
		t.Fatalf("unassigned teammate must see task in list: page=%v err=%v", page, err)
	}
	if _, err := repo.AddComment(ctx, teammate, false, task.ID, "Комментарий другого участника"); err != nil {
		t.Fatalf("unassigned teammate must be able to comment: %v", err)
	}
	if task.StartedAt != nil || task.WorkingStartedDate != nil {
		t.Fatal("planned task must not have an actual work start date")
	}

	// Создатель не получает право менять статус автоматически: для обычного пользователя требуется назначение.
	if _, err := repo.Transition(ctx, creator, false, task.ID, "in_progress", ""); err == nil {
		t.Fatal("unassigned creator must not be allowed to change task status")
	}
	// Дата создания намеренно отличается от фактического начала работ.
	if _, err := pool.Exec(ctx, `UPDATE tasks SET created_at='2026-12-11 09:00:00+03' WHERE id=$1`, task.ID); err != nil {
		t.Fatalf("set task creation date: %v", err)
	}

	task, err = repo.Transition(ctx, assignee, false, task.ID, "in_progress", "")
	if err != nil { t.Fatalf("start task: %v", err) }
	if task.StartedAt == nil || task.WorkingStartedDate == nil {
		t.Fatal("transition to in_progress must set actual work start")
	}
	loc, _ := time.LoadLocation("Europe/Moscow")
	if *task.WorkingStartedDate != task.StartedAt.In(loc).Format("2006-01-02") {
		t.Fatalf("working_started_date does not match Moscow date: %s", *task.WorkingStartedDate)
	}
	if task.CreatedAt.In(loc).Format("2006-01-02") != "2026-12-11" {
		t.Fatalf("created_at was unexpectedly changed: %s", task.CreatedAt.In(loc))
	}

	if _, err := repo.Transition(ctx, assignee, false, task.ID, "testing", ""); err != nil { t.Fatalf("move to testing: %v", err) }
	if _, err := repo.Transition(ctx, assignee, false, task.ID, "successful", ""); err != nil { t.Fatalf("complete task: %v", err) }
	task, err = repo.Transition(ctx, assignee, false, task.ID, "in_progress", "Требуется доработка")
	if err != nil { t.Fatalf("reopen task: %v", err) }
	if task.CycleNumber != 2 || task.StartedAt == nil {
		t.Fatalf("rework must start a new cycle, got cycle %d", task.CycleNumber)
	}
	var closedCycles int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM task_cycles WHERE task_id=$1 AND is_current=FALSE AND completed_at IS NOT NULL
	`, task.ID).Scan(&closedCycles); err != nil { t.Fatal(err) }
	if closedCycles != 1 { t.Fatalf("expected one preserved completed cycle, got %d", closedCycles) }

	comment, err := repo.AddComment(ctx, assignee, false, task.ID, "Комментарий исполнителя")
	if err != nil { t.Fatalf("add comment: %v", err) }
	if _, err := repo.EditComment(ctx, assignee, false, comment.ID, "Изменённый комментарий"); err != nil {
		t.Fatalf("edit own comment: %v", err)
	}
	history, err := repo.History(ctx, creator, false, task.ID, 2, "")
	if err != nil { t.Fatalf("list history: %v", err) }
	if !history.HasMore || len(history.Items) != 2 || history.NextCursor == "" {
		t.Fatalf("history pagination failed: %+v", history)
	}

	if _, err := repo.Update(ctx, creator, false, task.ID, taskapp.UpdateInput{
		RemoveAssigneeIDs: []string{assignee},
	}); err != nil { t.Fatalf("remove assignee: %v", err) }
	if _, err := repo.Get(ctx, assignee, false, task.ID); err != nil {
		t.Fatalf("removed assignee must retain team-wide task visibility, got %v", err)
	}
	if _, err := repo.EditComment(ctx, assignee, false, comment.ID, "Изменение собственного комментария"); err != nil {
		t.Fatalf("team member must retain access to own comment: %v", err)
	}

	if err := repo.Archive(ctx, creator, false, task.ID, true); err != nil { t.Fatalf("archive task: %v", err) }
	if err := repo.Archive(ctx, creator, false, task.ID, true); err != nil { t.Fatalf("repeat archive: %v", err) }
	if err := repo.Archive(ctx, creator, false, task.ID, false); err != nil { t.Fatalf("unarchive task: %v", err) }
	var archiveEvents int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM task_events WHERE task_id=$1 AND event_type='archived'
	`, task.ID).Scan(&archiveEvents); err != nil { t.Fatal(err) }
	if archiveEvents != 1 { t.Fatalf("idempotent archive should write one event, got %d", archiveEvents) }
}
