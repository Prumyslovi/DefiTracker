package postgres

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	notifyapp "defitracker/internal/application/notifications"
	recapp "defitracker/internal/application/recurrence"
	taskapp "defitracker/internal/application/tasks"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func openIntegrationPool(t *testing.T) (*pgxpool.Pool, context.Context) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" { t.Skip("TEST_DATABASE_URL is not set") }
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil { t.Fatal(err) }
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil { t.Fatal(err) }
	return pool, ctx
}

func openIntegrationAppPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_APP_DATABASE_URL")
	if dsn == "" { t.Skip("TEST_APP_DATABASE_URL is not set") }
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil { t.Fatal(err) }
	if err := pool.Ping(ctx); err != nil { pool.Close(); t.Fatal(err) }
	t.Cleanup(pool.Close)
	return pool
}

func createIntegrationUser(t *testing.T, pool *pgxpool.Pool, ctx context.Context) string {
	t.Helper()
	var id string
	err := pool.QueryRow(ctx, "INSERT INTO users(email,password_hash,first_name,last_name,role,is_active) VALUES('integration-'||gen_random_uuid()::text||'@example.test','test-hash','Test','User','user',TRUE) RETURNING id::text").Scan(&id)
	if err != nil { t.Fatalf("create integration user: %v", err) }
	return id
}

func TestRecurringSeriesGenerationAndDecisionPostgres(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	creator := createIntegrationUser(t, pool, ctx)
	responsible := createIntegrationUser(t, pool, ctx)
	appPool := openIntegrationAppPool(t)
	loc, _ := time.LoadLocation("Europe/Moscow")
	now := time.Now().In(loc)
	due := time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, loc)

	seriesRepo := NewRecurrenceRepository(appPool)
	series, err := seriesRepo.Create(ctx, creator, recapp.CreateInput{
		Title: "Ежемесячная проверка",
		Description: "Интеграционный тест",
		ResponsibleID: responsible,
		IntervalValue: 1,
		IntervalUnit: "month",
		NextDueDate: due,
		AssigneeIDs: []string{responsible},
	})
	if err != nil { t.Fatalf("create recurring series: %v", err) }

	created, err := seriesRepo.ProcessDue(ctx, 100)
	if err != nil { t.Fatalf("process due series: %v", err) }
	if created != 1 { t.Fatalf("expected one occurrence, got %d", created) }
	occurrences, err := seriesRepo.ListOccurrences(ctx, creator, true, series.ID, 10)
	if err != nil { t.Fatalf("list occurrences: %v", err) }
	if len(occurrences) != 1 || occurrences[0].Continuation != "pending" {
		t.Fatalf("unexpected generated occurrences: %+v", occurrences)
	}

	taskRepo := NewTaskRepository(appPool)
	taskID := occurrences[0].TaskID
	if _, err := taskRepo.Transition(ctx, responsible, false, taskID, "in_progress", ""); err != nil {
		t.Fatalf("start occurrence: %v", err)
	}
	if _, err := taskRepo.Transition(ctx, responsible, false, taskID, "testing", ""); err != nil {
		t.Fatalf("test occurrence: %v", err)
	}
	if _, err := taskRepo.Transition(ctx, responsible, false, taskID, "successful", ""); err != nil {
		t.Fatalf("complete occurrence: %v", err)
	}
	if _, err := seriesRepo.UpdateStatus(ctx, creator, false, series.ID, "paused"); err != nil {
		t.Fatalf("pause series: %v", err)
	}
	if err := seriesRepo.DecideContinuation(ctx, responsible, false, occurrences[0].ID, "continued"); err != nil {
		t.Fatalf("continue paused series: %v", err)
	}

	var nextDue time.Time
	var status string
	if err := pool.QueryRow(ctx, "SELECT next_due_date,status::text FROM regular_series WHERE id=$1", series.ID).Scan(&nextDue, &status); err != nil {
		t.Fatal(err)
	}
	want := recapp.NextDueDate(due, 1, "month")
	if nextDue.Format("2006-01-02") != want.Format("2006-01-02") || status != "paused" {
		t.Fatalf("continued paused series has wrong schedule: due=%s status=%s", nextDue.Format("2006-01-02"), status)
	}
	if err := seriesRepo.DecideContinuation(ctx, responsible, false, occurrences[0].ID, "continued"); err != recapp.ErrInvalidInput {
		t.Fatalf("duplicate continuation decision should be rejected, got %v", err)
	}
	if _, err := seriesRepo.UpdateStatus(ctx, creator, false, series.ID, "active"); err != nil {
		t.Fatalf("reactivate series: %v", err)
	}
	created, err = seriesRepo.ProcessDue(ctx, 100)
	if err != nil { t.Fatalf("process future series: %v", err) }
	if created != 0 { t.Fatalf("future occurrence was generated early: %d", created) }
}

func TestAnalyticsAndDeadlineNotificationsPostgres(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	creator := createIntegrationUser(t, pool, ctx)
	outsideUser := createIntegrationUser(t, pool, ctx)
	appPool := openIntegrationAppPool(t)
	taskRepo := NewTaskRepository(appPool)

	loc, _ := time.LoadLocation("Europe/Moscow")
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	yesterday := today.AddDate(0, 0, -1)

	completedTask, err := taskRepo.Create(ctx, creator, taskapp.CreateInput{
		Title: "Задача для аналитики",
		Priority: "high",
		AssigneeIDs: []string{creator},
		PlannedStartDate: &today,
		PlannedDueDate: &today,
	})
	if err != nil { t.Fatalf("create completed task: %v", err) }
	if _, err := taskRepo.AddComment(ctx, creator, false, completedTask.ID, "Упоминание для глобального поиска"); err != nil {
		t.Fatalf("не удалось добавить комментарий для проверки поиска: %v", err)
	}
	searchResults, err := NewGlobalSearchRepository(appPool).Search(ctx, creator, false, "глобального поиска", 30)
	if err != nil { t.Fatalf("не удалось выполнить поиск по рабочему пространству: %v", err) }
	foundComment := false
	for _, item := range searchResults {
		if item.Type == "comment" && item.TaskID == completedTask.ID { foundComment = true; break }
	}
	if !foundComment { t.Fatalf("глобальный поиск не вернул подходящий комментарий: %+v", searchResults) }
	if _, err := taskRepo.Transition(ctx, creator, false, completedTask.ID, "in_progress", ""); err != nil { t.Fatal(err) }
	if _, err := taskRepo.Transition(ctx, creator, false, completedTask.ID, "testing", ""); err != nil { t.Fatal(err) }
	if _, err := taskRepo.Transition(ctx, creator, false, completedTask.ID, "successful", ""); err != nil { t.Fatal(err) }
	// Повторный запуск должен учитываться как отдельный завершённый цикл.
	if _, err := taskRepo.Transition(ctx, creator, false, completedTask.ID, "in_progress", "Повторный цикл"); err != nil { t.Fatal(err) }
	if _, err := taskRepo.Transition(ctx, creator, false, completedTask.ID, "testing", ""); err != nil { t.Fatal(err) }
	if _, err := taskRepo.Transition(ctx, creator, false, completedTask.ID, "successful", ""); err != nil { t.Fatal(err) }

	// Отчёт истории не должен раскрывать события чужих задач.
	teamHistory, err := taskRepo.HistoryReport(ctx, outsideUser, false, taskapp.HistoryReportFilter{Limit: 100})
	if err != nil { t.Fatalf("load team history report: %v", err) }
	foundTeamEvent := false
	for _, event := range teamHistory.Items {
		if event.TaskID == completedTask.ID { foundTeamEvent = true; break }
	}
	if !foundTeamEvent { t.Fatal("team member must see history of another member's active task") }
	for _, event := range teamHistory.Items {
		if event.TaskID == completedTask.ID && event.EventType == "status_changed" && event.DurationSeconds == nil {
			t.Fatal("status history report must include the duration of a status")
		}
	}

	overdueTask, err := taskRepo.Create(ctx, creator, taskapp.CreateInput{
		Title: "Просроченная задача",
		Priority: "critical",
		AssigneeIDs: []string{creator},
		PlannedStartDate: &yesterday,
		PlannedDueDate: &yesterday,
	})
	if err != nil { t.Fatalf("create overdue task: %v", err) }

	notificationRepo := NewNotificationRepository(appPool)
	firstCount, err := notificationRepo.GenerateDeadlineReminders(ctx)
	if err != nil { t.Fatalf("generate deadline reminders: %v", err) }
	secondCount, err := notificationRepo.GenerateDeadlineReminders(ctx)
	if err != nil { t.Fatalf("repeat deadline reminders: %v", err) }
	if firstCount != 1 || secondCount != 0 {
		t.Fatalf("deadline reminders must be idempotent, got first=%d second=%d", firstCount, secondCount)
	}

	page, err := notificationRepo.List(ctx, creator, notifyapp.Filter{Limit: 10})
	if err != nil { t.Fatalf("list notifications: %v", err) }
	if len(page.Items) != 1 || page.UnreadCount != 1 || page.Items[0].TaskID == nil || *page.Items[0].TaskID != overdueTask.ID {
		t.Fatalf("unexpected notification feed: %+v", page)
	}
	if err := notificationRepo.MarkRead(ctx, creator, page.Items[0].ID); err != nil { t.Fatalf("mark notification read: %v", err) }

	analyticsRepo := NewAnalyticsRepository(appPool)
	dashboard, err := analyticsRepo.Dashboard(ctx, "", today, today)
	if err != nil { t.Fatalf("load analytics dashboard: %v", err) }
	if dashboard.CreatedInPeriod < 2 || dashboard.CompletedInPeriod < 2 || dashboard.OverdueTasks < 1 {
		t.Fatalf("analytics counters are incorrect: %+v", dashboard)
	}
	teamView, err := analyticsRepo.Dashboard(ctx, "", today, today)
	if err != nil { t.Fatalf("load team analytics: %v", err) }
	if teamView.OpenTasks < 1 || teamView.CreatedInPeriod < 2 || teamView.CompletedInPeriod < 2 {
		t.Fatalf("team member must see analytics for all active team tasks and repeated cycles: %+v", teamView)
	}
	selectedView, err := analyticsRepo.Dashboard(ctx, creator, today, today)
	if err != nil { t.Fatalf("load analytics for selected employee: %v", err) }
	if selectedView.CreatedInPeriod != 2 || selectedView.CompletedInPeriod < 2 {
		t.Fatalf("employee filter must include only tasks assigned to that employee: %+v", selectedView)
	}
	if len(selectedView.EmployeeLoad) != 1 || selectedView.EmployeeLoad[0].TasksByStatus["planned"] < 1 || selectedView.EmployeeLoad[0].TasksByStatus["successful"] < 1 {
		t.Fatalf("employee load must include task counts for each status: %+v", selectedView.EmployeeLoad)
	}
}

func TestHelpdeskTaskCanBeUnlinkedPostgres(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	appPool := openIntegrationAppPool(t)
	actor := createIntegrationUser(t, pool, ctx)

	var submitterID, requestID, oldTokenHash string
	if err := pool.QueryRow(ctx, `
		INSERT INTO helpdesk_submitters(first_name,last_name,department,access_token_hash,created_by)
		VALUES('Тест','Заявитель','ИТ',encode(gen_random_bytes(32),'hex'),$1)
		RETURNING id::text,access_token_hash
	`, actor).Scan(&submitterID,&oldTokenHash); err != nil {
		t.Fatalf("create helpdesk submitter: %v", err)
	}
	newTokenHash := strings.Repeat("c",64)
	helpdeskRepository := NewHelpdeskRepository(appPool)
	if err := helpdeskRepository.RotateSubmitterToken(ctx,submitterID,newTokenHash,[]byte("encrypted-token")); err != nil {
		t.Fatalf("rotate submitter token: %v",err)
	}
	if submitter,err := helpdeskRepository.PublicSubmitter(ctx,oldTokenHash); err != nil || submitter.ID!=submitterID {
		t.Fatalf("old public link stopped working after token rotation: submitter=%+v err=%v",submitter,err)
	}
	if submitter,err := helpdeskRepository.PublicSubmitter(ctx,newTokenHash); err != nil || submitter.ID!=submitterID {
		t.Fatalf("new public link does not work after token rotation: submitter=%+v err=%v",submitter,err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO helpdesk_requests(submitter_id,title,description,impact,status)
		VALUES($1,'Тестовая заявка','Описание для проверки связи задач','work_convenience','new')
		RETURNING id::text
	`, submitterID).Scan(&requestID); err != nil {
		t.Fatalf("create helpdesk request: %v", err)
	}

	var attachmentID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO helpdesk_request_attachments(request_id,storage_key,original_name,media_type,size_bytes,sha256,data)
		VALUES($1,gen_random_uuid()::text,'test.txt','text/plain',1,repeat('a',64),decode('61','hex'))
		RETURNING id::text
	`, requestID).Scan(&attachmentID); err != nil {
		t.Fatalf("create helpdesk attachment: %v", err)
	}
	deleted, err := appPool.Exec(ctx, `DELETE FROM helpdesk_request_attachments WHERE id=$1 AND request_id=$2`, attachmentID, requestID)
	if err != nil {
		t.Fatalf("delete helpdesk attachment through application role: %v", err)
	}
	if deleted.RowsAffected() != 1 {
		t.Fatalf("expected one deleted attachment, got %d", deleted.RowsAffected())
	}

	task, err := NewTaskRepository(appPool).Create(ctx, actor, taskapp.CreateInput{
		Title: "Задача для проверки отвязки",
		Priority: "normal",
	})
	if err != nil {
		t.Fatalf("create linked task: %v", err)
	}

	var taskAttachmentID string
	if err := appPool.QueryRow(ctx, `
		INSERT INTO task_attachments(task_id,uploaded_by,storage_key,original_name,media_type,size_bytes,sha256,data)
		VALUES($1,$2,gen_random_uuid()::text,'task.txt','text/plain',1,repeat('b',64),decode('62','hex'))
		RETURNING id::text
	`, task.ID, actor).Scan(&taskAttachmentID); err != nil {
		t.Fatalf("create task attachment: %v", err)
	}
	deletedTaskFile, err := appPool.Exec(ctx, `DELETE FROM task_attachments WHERE id=$1 AND task_id=$2`, taskAttachmentID, task.ID)
	if err != nil {
		t.Fatalf("delete task attachment through application role: %v", err)
	}
	if deletedTaskFile.RowsAffected() != 1 {
		t.Fatalf("expected one deleted task attachment, got %d", deletedTaskFile.RowsAffected())
	}

	repository := NewHelpdeskRepository(appPool)
	linked, err := repository.LinkTask(ctx, requestID, task.ID, actor)
	if err != nil {
		t.Fatalf("link task to request: %v", err)
	}
	if len(linked.Tasks) != 1 || linked.Tasks[0].TaskID != task.ID {
		t.Fatalf("task was not linked: %+v", linked.Tasks)
	}
	if err := repository.UnlinkTask(ctx, requestID, task.ID, actor); err != nil {
		t.Fatalf("unlink task from request: %v", err)
	}
	updated, err := repository.Get(ctx, requestID)
	if err != nil {
		t.Fatalf("reload request after unlink: %v", err)
	}
	if len(updated.Tasks) != 0 {
		t.Fatalf("task link remains after unlink: %+v", updated.Tasks)
	}
}

func TestDirectorReportCanBeSavedAndUpdatedPostgres(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	appPool := openIntegrationAppPool(t)
	actor := createIntegrationUser(t, pool, ctx)

	previousMode := gin.Mode()
	gin.SetMode(gin.TestMode)
	t.Cleanup(func() { gin.SetMode(previousMode) })

	handler := NewDirectorReportHandler(appPool)
	router := gin.New()
	router.PUT("/reports/director/:month", func(c *gin.Context) {
		c.Set("user_id", actor)
		handler.Save(c)
	})
	router.GET("/reports/director/:month", handler.Get)

	for _, content := range []string{"Первый вариант", "Обновлённый вариант"} {
		body := `{"content":"` + content + `"}`
		request := httptest.NewRequest(http.MethodPut, "/reports/director/2026-12", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("save director report returned %d: %s", response.Code, response.Body.String())
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/reports/director/2026-12", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("get director report returned %d: %s", response.Code, response.Body.String())
	}
	var result struct { Content string `json:"content"` }
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode director report: %v", err)
	}
	if result.Content != "Обновлённый вариант" {
		t.Fatalf("expected latest report content, got %q", result.Content)
	}
	var count int
	if err := appPool.QueryRow(ctx, `SELECT COUNT(*) FROM director_reports WHERE report_month='2026-12-01'`).Scan(&count); err != nil {
		t.Fatalf("count director report rows: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected one report row for month, got %d", count)
	}
}
