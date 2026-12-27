package postgres

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	meetingapp "defitracker/internal/application/meetings"
	reportsapp "defitracker/internal/application/reports"
	notifyapp "defitracker/internal/application/notifications"
	recapp "defitracker/internal/application/recurrence"
	taskapp "defitracker/internal/application/tasks"
	helpdeskapp "defitracker/internal/application/helpdesk"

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


// cleanupIntegrationTaskData удаляет тестовые задачи и все связанные с ними записи.
func cleanupIntegrationTaskData(ctx context.Context, pool *pgxpool.Pool, creator string, additionalUsers ...string) {
	userIDs := append([]string{creator}, additionalUsers...)
	_, _ = pool.Exec(ctx, `DELETE FROM notifications WHERE user_id=ANY($1::uuid[]) OR task_id IN (SELECT id FROM tasks WHERE created_by=$2)`, userIDs, creator)
	_, _ = pool.Exec(ctx, `DELETE FROM task_comment_versions WHERE comment_id IN (SELECT id FROM task_comments WHERE task_id IN (SELECT id FROM tasks WHERE created_by=$1))`, creator)
	for _, table := range []string{"task_status_history", "task_events", "task_versions", "task_comments", "task_assignees", "task_cycles", "task_tags", "regular_occurrences", "helpdesk_request_tasks", "task_attachments"} {
		_, _ = pool.Exec(ctx, "DELETE FROM "+table+" WHERE task_id IN (SELECT id FROM tasks WHERE created_by=$1)", creator)
	}
	_, _ = pool.Exec(ctx, `DELETE FROM tasks WHERE created_by=$1`, creator)
	_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=ANY($1::uuid[])`, userIDs)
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
	t.Cleanup(func() { cleanupIntegrationTaskData(context.Background(), pool, creator, outsideUser) })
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
	if tested, err := taskRepo.Get(ctx, creator, false, completedTask.ID); err != nil || tested.TestingAt == nil { t.Fatalf("дата передачи задачи на тестирование не сохранена: task=%+v err=%v", tested, err) }
	if _, err := taskRepo.Transition(ctx, creator, false, completedTask.ID, "successful", ""); err != nil { t.Fatal(err) }
	// Повторный запуск должен учитываться как отдельный завершённый цикл.
	if _, err := taskRepo.Transition(ctx, creator, false, completedTask.ID, "in_progress", "Повторный цикл"); err != nil { t.Fatal(err) }
	if _, err := taskRepo.Transition(ctx, creator, false, completedTask.ID, "testing", ""); err != nil { t.Fatal(err) }
	if tested, err := taskRepo.Get(ctx, creator, false, completedTask.ID); err != nil || tested.TestingAt == nil { t.Fatalf("дата передачи задачи на тестирование не сохранена: task=%+v err=%v", tested, err) }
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


func TestMonthlyReportTasksReflectCompletedWorkPostgres(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	appPool := openIntegrationAppPool(t)
	creator := createIntegrationUser(t, pool, ctx)
	t.Cleanup(func() { cleanupIntegrationTaskData(context.Background(), pool, creator) })

	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil { t.Fatalf("загрузка часового пояса: %v", err) }
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	taskRepo := NewTaskRepository(appPool)
	createTask := func(title string) *taskapp.Task {
		t.Helper()
		item, createErr := taskRepo.Create(ctx, creator, taskapp.CreateInput{
			Title: title, Priority: "normal", AssigneeIDs: []string{creator},
			PlannedStartDate: &today, PlannedDueDate: &today,
		})
		if createErr != nil { t.Fatalf("создание задачи %q: %v", title, createErr) }
		return item
	}
	transition := func(taskID, status string) {
		t.Helper()
		if _, transitionErr := taskRepo.Transition(ctx, creator, false, taskID, status, ""); transitionErr != nil {
			t.Fatalf("переход задачи %s в статус %s: %v", taskID, status, transitionErr)
		}
	}

	successfulTask := createTask("Фактически завершённая задача")
	transition(successfulTask.ID, "in_progress")
	transition(successfulTask.ID, "testing")
	transition(successfulTask.ID, "successful")

	testingTask := createTask("Выполнена, ожидает проверки")
	transition(testingTask.ID, "in_progress")
	transition(testingTask.ID, "testing")

	irrelevantTask := createTask("Неактуальная задача")
	transition(irrelevantTask.ID, "in_progress")
	if _, err := taskRepo.Transition(ctx, creator, false, irrelevantTask.ID, "not_relevant", "Больше не требуется"); err != nil {
		t.Fatalf("перевод задачи в неактуальные: %v", err)
	}

	plannedTask := createTask("Задача без факта выполнения")
	monthlyTasks, err := NewDirectorReportRepository(appPool).ListMonthlyCompletedTasks(ctx, today)
	if err != nil { t.Fatalf("получение фактически выполненных задач: %v", err) }

	foundSuccessful, foundTesting := false, false
	for _, item := range monthlyTasks {
		switch item.ID {
		case successfulTask.ID:
			foundSuccessful = item.Status == "successful" && item.CycleNumber == 1
		case testingTask.ID:
			foundTesting = item.Status == "testing"
		case irrelevantTask.ID, plannedTask.ID:
			t.Fatalf("задача без фактического завершения не должна попасть в выполненные: %+v", item)
		}
	}
	if !foundSuccessful { t.Fatalf("завершённая задача отсутствует в месячном отчёте: %+v", monthlyTasks) }
	if !foundTesting { t.Fatalf("задача на тестировании должна считаться выполненной работой: %+v", monthlyTasks) }
}

func TestHelpdeskTaskCanBeUnlinkedPostgres(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	appPool := openIntegrationAppPool(t)
	actor := createIntegrationUser(t, pool, ctx)

	var noteID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO notes(owner_id,title,content)
		VALUES($1,'Заметка для проверки вложений','Тестовое содержимое')
		RETURNING id::text
	`, actor).Scan(&noteID); err != nil {
		t.Fatalf("create note for attachment test: %v", err)
	}
	var noteAttachmentID string
	if err := appPool.QueryRow(ctx, `
		INSERT INTO note_attachments(note_id,owner_id,storage_key,original_name,media_type,size_bytes,sha256,data)
		VALUES($1,$2,gen_random_uuid()::text,'note.txt','text/plain',1,repeat('c',64),decode('63','hex'))
		RETURNING id::text
	`, noteID, actor).Scan(&noteAttachmentID); err != nil {
		t.Fatalf("create note attachment through application role: %v", err)
	}
	var noteAttachmentData []byte
	if err := appPool.QueryRow(ctx, `SELECT data FROM note_attachments WHERE id=$1 AND note_id=$2`, noteAttachmentID, noteID).Scan(&noteAttachmentData); err != nil {
		t.Fatalf("read note attachment through application role: %v", err)
	}
	if string(noteAttachmentData) != "c" {
		t.Fatalf("note attachment content was not preserved: %q", noteAttachmentData)
	}
	if _, err := appPool.Exec(ctx, `DELETE FROM note_attachments WHERE id=$1 AND note_id=$2`, noteAttachmentID, noteID); err != nil {
		t.Fatalf("delete note attachment through application role: %v", err)
	}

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

	if _, err := helpdeskRepository.UpdateStatus(ctx, requestID, actor, helpdeskapp.StatusInput{Status: "accepted"}); err != helpdeskapp.ErrConflict {
		t.Fatalf("new request must not skip clarification and become accepted, got %v", err)
	}
	if _, err := helpdeskRepository.UpdateStatus(ctx, requestID, actor, helpdeskapp.StatusInput{Status: "under_review"}); err != nil {
		t.Fatalf("move clarified request to review: %v", err)
	}
	if _, err := helpdeskRepository.UpdateStatus(ctx, requestID, actor, helpdeskapp.StatusInput{Status: "accepted"}); err != nil {
		t.Fatalf("accept request after clarification: %v", err)
	}

	var requestNotificationID string
	if err := appPool.QueryRow(ctx, `
		INSERT INTO notifications(user_id,request_id,type,title,message)
		VALUES($1,$2,'helpdesk_submitted','Новая заявка','Проверка связи с заявкой')
		RETURNING id::text
	`, actor, requestID).Scan(&requestNotificationID); err != nil {
		t.Fatalf("create notification linked to helpdesk request: %v", err)
	}
	var linkedRequestID string
	if err := appPool.QueryRow(ctx, `SELECT request_id::text FROM notifications WHERE id=$1`, requestNotificationID).Scan(&linkedRequestID); err != nil {
		t.Fatalf("read helpdesk notification link: %v", err)
	}
	if linkedRequestID != requestID {
		t.Fatalf("notification points to wrong request: got %s want %s", linkedRequestID, requestID)
	}

	var attachmentID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO helpdesk_request_attachments(request_id,storage_key,original_name,media_type,size_bytes,sha256,data)
		VALUES($1,gen_random_uuid()::text,'test.txt','text/plain',1,repeat('a',64),decode('61','hex'))
		RETURNING id::text
	`, requestID).Scan(&attachmentID); err != nil {
		t.Fatalf("create helpdesk attachment: %v", err)
	}
	var attachmentData []byte
	if err := appPool.QueryRow(ctx, `SELECT data FROM helpdesk_request_attachments WHERE id=$1`, attachmentID).Scan(&attachmentData); err != nil {
		t.Fatalf("read helpdesk attachment content: %v", err)
	}
	if string(attachmentData) != "a" {
		t.Fatalf("helpdesk attachment content was not preserved: %q", attachmentData)
	}
	publicRequests, err := helpdeskRepository.PublicRequests(ctx, newTokenHash)
	if err != nil {
		t.Fatalf("list public requests with attachments: %v", err)
	}
	if len(publicRequests) != 1 || len(publicRequests[0].Attachments) != 1 || publicRequests[0].Attachments[0].ID != attachmentID {
		t.Fatalf("public request must include its attachment metadata: %+v", publicRequests)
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

func TestMeetingInvitationsResponsesAndReschedulePostgres(t *testing.T) {
	pool,ctx:=openIntegrationPool(t)
	appPool:=openIntegrationAppPool(t)
	creator:=createIntegrationUser(t,pool,ctx)
	invitee:=createIntegrationUser(t,pool,ctx)
	outsider:=createIntegrationUser(t,pool,ctx)
	var tokenHash,submitterID string
	if err:=pool.QueryRow(ctx,`
		INSERT INTO helpdesk_submitters(first_name,last_name,department,access_token_hash,created_by)
		VALUES('Анна','Заявитель','ИТ',encode(gen_random_bytes(32),'hex'),$1)
		RETURNING id::text,access_token_hash
	`,creator).Scan(&submitterID,&tokenHash);err!=nil{t.Fatalf("создание заявителя: %v",err)}
	t.Cleanup(func(){
		cleanupCtx:=context.Background()
		_,_=pool.Exec(cleanupCtx,`DELETE FROM notifications WHERE user_id IN ($1,$2,$3) OR meeting_id IN (SELECT id FROM meetings WHERE created_by=$1)`,creator,invitee,outsider)
		_,_=pool.Exec(cleanupCtx,`DELETE FROM helpdesk_submitter_notifications WHERE submitter_id=$1 OR meeting_id IN (SELECT id FROM meetings WHERE created_by=$2)`,submitterID,creator)
		_,_=pool.Exec(cleanupCtx,`DELETE FROM meetings WHERE created_by=$1`,creator)
		_,_=pool.Exec(cleanupCtx,`DELETE FROM helpdesk_submitters WHERE id=$1`,submitterID)
		_,_=pool.Exec(cleanupCtx,`DELETE FROM users WHERE id IN ($1,$2,$3)`,creator,invitee,outsider)
	})

	repository:=NewMeetingRepository(appPool)
	service:=meetingapp.NewService(repository)
	pastStart:=time.Now().Add(-2*time.Hour)
	if _,err:=service.Create(ctx,creator,meetingapp.CreateInput{Title:"Встреча в прошлом",StartsAt:pastStart,EndsAt:pastStart.Add(time.Hour)});err!=meetingapp.ErrInvalidInput{t.Fatalf("создание встречи в прошлом должно быть запрещено: %v",err)}
	start:=time.Now().Add(48*time.Hour).Truncate(time.Minute)
	created,err:=service.Create(ctx,creator,meetingapp.CreateInput{
		Title:"Проверка интеграции встреч",
		Purpose:"Проверить приглашения и перенос времени",
		Description:"Тестовая встреча",
		StartsAt:start,
		EndsAt:start.Add(time.Hour),
		InternalParticipantIDs:[]string{invitee},
		SubmitterIDs:[]string{submitterID},
		ExternalParticipants:[]meetingapp.ExternalParticipantInput{{Company:"Тестовая компания",FirstName:"Иван",LastName:"Тестов",Contact:"test@example.test"}},
	})
	if err!=nil{t.Fatalf("создание встречи: %v",err)}
	if len(created.InternalParticipants)!=2||len(created.SubmitterParticipants)!=1||len(created.ExternalParticipants)!=1{t.Fatalf("не все участники сохранены: %+v",created)}
	var internalInvitations,submitterInvitations int
	if err:=appPool.QueryRow(ctx,`SELECT COUNT(*) FROM notifications WHERE user_id=$1 AND meeting_id=$2 AND type='meeting_invitation'`,invitee,created.ID).Scan(&internalInvitations);err!=nil{t.Fatal(err)}
	if err:=appPool.QueryRow(ctx,`SELECT COUNT(*) FROM helpdesk_submitter_notifications WHERE submitter_id=$1 AND meeting_id=$2`,submitterID,created.ID).Scan(&submitterInvitations);err!=nil{t.Fatal(err)}
	if internalInvitations!=1||submitterInvitations!=1{t.Fatalf("приглашения не созданы: внутренние=%d заявители=%d",internalInvitations,submitterInvitations)}

	proposedStart:=start.Add(2*time.Hour)
	proposedEnd:=proposedStart.Add(time.Hour)
	pastProposalStart:=time.Now().Add(-time.Hour)
	pastProposalEnd:=pastProposalStart.Add(time.Hour)
	if err:=service.RespondInternal(ctx,invitee,created.ID,meetingapp.ResponseInput{Response:"time_proposed",ProposedStartAt:&pastProposalStart,ProposedEndAt:&pastProposalEnd});err!=meetingapp.ErrInvalidInput{t.Fatalf("предложение времени в прошлом должно быть запрещено: %v",err)}
	if err:=service.RespondInternal(ctx,invitee,created.ID,meetingapp.ResponseInput{Response:"time_proposed",ProposedStartAt:&proposedStart,ProposedEndAt:&proposedEnd,Comment:"Предлагаю перенести"});err!=nil{t.Fatalf("предложение внутреннего участника: %v",err)}
	if err:=service.AcceptProposal(ctx,invitee,created.ID,"internal",invitee);err!=meetingapp.ErrForbidden{t.Fatalf("обычный участник не должен одобрять перенос, получено: %v",err)}
	items,err:=repository.List(ctx,creator);if err!=nil{t.Fatal(err)}
	if len(items)!=1{t.Fatalf("ожидалась одна встреча у организатора, получено %d",len(items))}
	outsiderItems,err:=repository.List(ctx,outsider);if err!=nil{t.Fatal(err)}
	if len(outsiderItems)!=1{t.Fatalf("встречи должны быть видны всей команде для тайм-менеджмента: %+v",outsiderItems)}
	if outsiderItems[0].IsParticipant||outsiderItems[0].Title!=""||outsiderItems[0].Purpose!=""||outsiderItems[0].Description!=""||outsiderItems[0].Outcome!=""||outsiderItems[0].CreatedBy!=""||outsiderItems[0].Status!=""||!outsiderItems[0].CreatedAt.IsZero()||!outsiderItems[0].UpdatedAt.IsZero(){t.Fatalf("посторонний сотрудник не должен видеть подробности встречи: %+v",outsiderItems[0])}
	if len(outsiderItems[0].InternalParticipants)!=2||len(outsiderItems[0].ExternalParticipants)!=1||outsiderItems[0].ExternalParticipants[0].Contact!=""{t.Fatalf("постороннему сотруднику доступен только состав участников без контактных данных: %+v",outsiderItems[0])}
	if !items[0].StartsAt.Equal(start){t.Fatalf("время изменилось до одобрения организатором: %s",items[0].StartsAt)}
	if err:=service.AcceptProposal(ctx,creator,created.ID,"internal",invitee);err!=nil{t.Fatalf("одобрение переноса организатором: %v",err)}
	items,err=repository.List(ctx,creator);if err!=nil{t.Fatal(err)}
	if !items[0].StartsAt.Equal(proposedStart){t.Fatalf("время встречи не изменено после одобрения организатором: %s",items[0].StartsAt)}
	responses:=map[string]string{}
	for _,person:=range items[0].InternalParticipants{responses[person.UserID]=person.Response}
	if responses[invitee]!="attending"||responses[creator]!="attending"{t.Fatalf("организатор и предложивший участник должны быть подтверждены, остальные должны ответить заново: %+v",responses)}
	if items[0].SubmitterParticipants[0].Response!="pending"{t.Fatalf("заявитель должен повторно подтвердить новое время: %+v",items[0].SubmitterParticipants[0])}

	publicItems,err:=service.PublicList(ctx,tokenHash);if err!=nil{t.Fatalf("список встреч заявителя: %v",err)}
	if len(publicItems)!=1||publicItems[0].MyResponse!="pending"{t.Fatalf("публичный список заявителя неверен: %+v",publicItems)}
	submitterStart:=proposedStart.Add(time.Hour)
	submitterEnd:=submitterStart.Add(time.Hour)
	if err:=service.RespondSubmitter(ctx,tokenHash,created.ID,meetingapp.ResponseInput{Response:"time_proposed",ProposedStartAt:&submitterStart,ProposedEndAt:&submitterEnd});err!=nil{t.Fatalf("предложение заявителя: %v",err)}
	if err:=service.AcceptProposal(ctx,creator,created.ID,"submitter",submitterID);err!=nil{t.Fatalf("принятие предложения заявителя: %v",err)}
	items,err=repository.List(ctx,creator);if err!=nil{t.Fatal(err)}
	if !items[0].StartsAt.Equal(submitterStart){t.Fatalf("время встречи не изменено по предложению заявителя: %s",items[0].StartsAt)}
	if items[0].SubmitterParticipants[0].Response!="attending"{t.Fatalf("принятое предложение заявителя не отмечено как подтверждение: %+v",items[0].SubmitterParticipants[0])}
	if err:=service.RespondSubmitter(ctx,tokenHash,created.ID,meetingapp.ResponseInput{Response:"attending"});err!=nil{t.Fatalf("подтверждение заявителем: %v",err)}
	publicItems,err=service.PublicList(ctx,tokenHash);if err!=nil{t.Fatal(err)}
	if publicItems[0].MyResponse!="attending"{t.Fatalf("ответ заявителя не сохранён: %+v",publicItems[0])}

	directStart:=submitterStart.Add(2*time.Hour)
	directEnd:=directStart.Add(time.Hour)
	if err:=service.Reschedule(ctx,creator,created.ID,directStart,directStart);err!=meetingapp.ErrInvalidInput{t.Fatalf("перенос с нулевой длительностью должен быть отклонён: %v",err)}
	pastRescheduleStart:=time.Now().Add(-time.Hour)
	if err:=service.Reschedule(ctx,creator,created.ID,pastRescheduleStart,pastRescheduleStart.Add(time.Hour));err!=meetingapp.ErrInvalidInput{t.Fatalf("перенос встречи в прошлое должен быть запрещён: %v",err)}
	if err:=service.Reschedule(ctx,creator,created.ID,directStart,directStart.Add(25*time.Hour));err!=meetingapp.ErrInvalidInput{t.Fatalf("перенос длительностью более суток должен быть отклонён: %v",err)}
	if err:=service.Reschedule(ctx,invitee,created.ID,directStart,directEnd);err!=meetingapp.ErrForbidden{t.Fatalf("обычный участник не должен напрямую переносить встречу: %v",err)}
	if err:=service.Reschedule(ctx,creator,created.ID,directStart,directEnd);err!=nil{t.Fatalf("прямой перенос организатором: %v",err)}
	items,err=repository.List(ctx,creator);if err!=nil{t.Fatal(err)}
	if !items[0].StartsAt.Equal(directStart){t.Fatalf("организатор не изменил время встречи: %s",items[0].StartsAt)}
	responses=map[string]string{}
	for _,person:=range items[0].InternalParticipants{responses[person.UserID]=person.Response}
	if responses[creator]!="attending"||responses[invitee]!="pending"{t.Fatalf("после прямого переноса организатор должен остаться подтверждённым, остальные ответить заново: %+v",responses)}
	if items[0].SubmitterParticipants[0].Response!="pending"{t.Fatalf("заявитель должен подтвердить новое время: %+v",items[0].SubmitterParticipants[0])}

	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil { t.Fatalf("загрузка часового пояса: %v", err) }
	meetingDate := directStart.In(moscow)
	dashboard, err := NewAnalyticsRepository(appPool).Dashboard(ctx, "", meetingDate, meetingDate)
	if err != nil { t.Fatalf("загрузка аналитики встреч: %v", err) }
	foundInvitee := false
	for _, employee := range dashboard.EmployeeLoad {
		if employee.UserID != invitee {
			continue
		}
		foundInvitee = true
		if employee.MeetingsByStatus["scheduled"] != 1 || employee.MeetingsByResponse["pending"] != 1 || employee.MeetingsMinutes != 60 {
			t.Fatalf("нагрузка должна учитывать запланированную встречу и подтверждённое участие: %+v", employee)
		}
		break
	}
	if !foundInvitee {
		t.Fatalf("участник встречи отсутствует в нагрузке команды: %+v", dashboard.EmployeeLoad)
	}
	if err:=service.RespondInternal(ctx,invitee,created.ID,meetingapp.ResponseInput{Response:"not_attending"});err!=nil{t.Fatalf("отказ от встречи: %v",err)}
	dashboard,err=NewAnalyticsRepository(appPool).Dashboard(ctx,invitee,meetingDate,meetingDate)
	if err!=nil{t.Fatalf("повторная загрузка аналитики после отказа: %v",err)}
	foundInvitee=false
	for _,employee:=range dashboard.EmployeeLoad{
		if employee.UserID!=invitee{continue}
		foundInvitee=true
		if employee.MeetingsCount!=0||employee.MeetingsMinutes!=0||employee.MeetingsByResponse["not_attending"]!=1{t.Fatalf("отказавшаяся встреча не должна занимать время сотрудника: %+v",employee)}
	}
	if !foundInvitee{t.Fatalf("участник не найден в аналитике после отказа: %+v",dashboard.EmployeeLoad)}
	if err:=service.SaveOutcome(ctx,creator,created.ID,"Слишком рано");err!=meetingapp.ErrConflict{t.Fatalf("итог нельзя сохранять до окончания встречи: %v",err)}
	if _,err:=pool.Exec(ctx,`UPDATE meetings SET starts_at=NOW()-INTERVAL '1 hour',ends_at=NOW()+INTERVAL '1 hour' WHERE id=$1`,created.ID);err!=nil{t.Fatal(err)}
	if err:=service.RespondInternal(ctx,invitee,created.ID,meetingapp.ResponseInput{Response:"attending"});err!=nil{t.Fatalf("во время встречи внутренний участник ещё может изменить ответ: %v",err)}
	if err:=service.Reschedule(ctx,creator,created.ID,directStart,directEnd);err!=nil{t.Fatalf("организатор может изменить время до фактического окончания встречи: %v",err)}
	if _,err:=pool.Exec(ctx,`UPDATE meetings SET starts_at=NOW()-INTERVAL '1 hour',ends_at=NOW()+INTERVAL '1 hour' WHERE id=$1`,created.ID);err!=nil{t.Fatal(err)}
	if err:=service.SaveOutcome(ctx,creator,created.ID,"Слишком рано");err!=meetingapp.ErrConflict{t.Fatalf("итог нельзя сохранять до фактического окончания встречи: %v",err)}
	if _,err:=pool.Exec(ctx,`UPDATE meetings SET ends_at=NOW()-INTERVAL '1 minute' WHERE id=$1`,created.ID);err!=nil{t.Fatal(err)}
	if err:=service.RespondInternal(ctx,invitee,created.ID,meetingapp.ResponseInput{Response:"not_attending"});err!=meetingapp.ErrNotFound{t.Fatalf("после окончания встречи нельзя менять ответы: %v",err)}
	if err:=service.Reschedule(ctx,creator,created.ID,directStart,directEnd);err!=meetingapp.ErrNotFound{t.Fatalf("после окончания встречи нельзя переносить время: %v",err)}
	if err:=service.SaveOutcome(ctx,invitee,created.ID,"Итог встречи");err!=meetingapp.ErrForbidden{t.Fatalf("заполнять итог может только организатор, получено: %v",err)}
	if err:=service.SaveOutcome(ctx,creator,created.ID,"## Принятые решения\\n\\n- Согласован план");err!=nil{t.Fatalf("сохранение итога завершённой встречи: %v",err)}
	items,err=repository.List(ctx,creator);if err!=nil{t.Fatal(err)}
	if items[0].Outcome!="## Принятые решения\\n\\n- Согласован план"{t.Fatalf("итог не сохранён: %q",items[0].Outcome)}
	publicItems,err=service.PublicList(ctx,tokenHash);if err!=nil{t.Fatal(err)}
	if publicItems[0].Outcome!=items[0].Outcome{t.Fatalf("участник не получил сохранённый итог: %+v",publicItems[0])}
	if err:=service.SaveOutcome(ctx,creator,created.ID,"");err!=nil{t.Fatalf("очистка итога встречи: %v",err)}
	items,err=repository.List(ctx,creator);if err!=nil{t.Fatal(err)}
	if items[0].Outcome!=""{t.Fatalf("пустой итог должен удалять прежний текст: %q",items[0].Outcome)}
	if err:=service.RespondInternal(ctx,invitee,created.ID,meetingapp.ResponseInput{Response:"attending"});err!=meetingapp.ErrNotFound{t.Fatalf("после завершения нельзя менять ответы: %v",err)}
	if err:=service.Reschedule(ctx,creator,created.ID,directStart,directEnd);err!=meetingapp.ErrNotFound{t.Fatalf("после завершения нельзя переносить встречу: %v",err)}
	if err:=service.RespondSubmitter(ctx,tokenHash,created.ID,meetingapp.ResponseInput{Response:"attending"});err!=meetingapp.ErrNotFound{t.Fatalf("заявитель не может отвечать после встречи: %v",err)}

	
}

func TestAnalyticsLongPeriodUsesMonthlyTrendPostgres(t *testing.T) {
	pool,ctx:=openIntegrationPool(t)
	appPool:=openIntegrationAppPool(t)
	actor:=createIntegrationUser(t,pool,ctx)
	from:=time.Date(1970,time.January,1,0,0,0,0,time.UTC)
	to:=time.Now()
	dashboard,err:=NewAnalyticsRepository(appPool).Dashboard(ctx,actor,from,to)
	if err!=nil{t.Fatalf("расчёт аналитики за всё время: %v",err)}
	if len(dashboard.Trend)>1000{t.Fatalf("длинный период должен агрегироваться по месяцам, получено точек: %d",len(dashboard.Trend))}
	if len(dashboard.Trend)<500{t.Fatalf("ожидались месячные точки за длительный период, получено: %d",len(dashboard.Trend))}
}

func TestHelpdeskTaskLinksManyToManyAndAutoCompletePostgres(t *testing.T) {
	pool,ctx:=openIntegrationPool(t)
	appPool:=openIntegrationAppPool(t)
	actor:=createIntegrationUser(t,pool,ctx)

	var submitterID string
	if err:=pool.QueryRow(ctx,`
		INSERT INTO helpdesk_submitters(first_name,last_name,department,access_token_hash,created_by)
		VALUES('Тест','Связи','ИТ',encode(gen_random_bytes(32),'hex'),$1)
		RETURNING id::text
	`,actor).Scan(&submitterID);err!=nil{t.Fatalf("создание заявителя: %v",err)}

	requestIDs:=make([]string,2)
	requestTitles:=[]string{"Первая заявка для проверки","Вторая заявка для проверки"}
	for i:=range requestIDs{
		if err:=pool.QueryRow(ctx,`
			INSERT INTO helpdesk_requests(submitter_id,title,description,impact,status)
			VALUES($1,$2,'Проверка связей задач','work_convenience','new')
			RETURNING id::text
		`,submitterID,requestTitles[i]).Scan(&requestIDs[i]);err!=nil{t.Fatalf("создание заявки %d: %v",i+1,err)}
	}

	taskRepo:=NewTaskRepository(appPool)
	tasks:=make([]*taskapp.Task,2)
	for i:=range tasks{
		title:="Задача для связи "+string(rune('А'+i))
		task,err:=taskRepo.Create(ctx,actor,taskapp.CreateInput{Title:title,Priority:"normal"})
		if err!=nil{t.Fatalf("создание задачи %d: %v",i+1,err)}
		tasks[i]=task
	}

	helpdeskRepo:=NewHelpdeskRepository(appPool)
	for _,pair:=range [][2]string{{requestIDs[0],tasks[0].ID},{requestIDs[0],tasks[1].ID},{requestIDs[1],tasks[0].ID}}{
		if _,err:=helpdeskRepo.LinkTask(ctx,pair[0],pair[1],actor);err!=nil{t.Fatalf("привязка задачи к заявке: %v",err)}
	}
	var total int
	if err:=appPool.QueryRow(ctx,`SELECT COUNT(*) FROM helpdesk_request_tasks WHERE request_id=ANY($1::uuid[])`,requestIDs).Scan(&total);err!=nil{t.Fatal(err)}
	if total!=3{t.Fatalf("ожидались три независимые связи многие-ко-многим, получено %d",total)}

	if err:=helpdeskRepo.UnlinkTask(ctx,requestIDs[0],tasks[0].ID,actor);err!=nil{t.Fatalf("отвязка задачи от первой заявки: %v",err)}
	var firstCount,secondCount int
	if err:=appPool.QueryRow(ctx,`SELECT COUNT(*) FROM helpdesk_request_tasks WHERE request_id=$1`,requestIDs[0]).Scan(&firstCount);err!=nil{t.Fatal(err)}
	if err:=appPool.QueryRow(ctx,`SELECT COUNT(*) FROM helpdesk_request_tasks WHERE request_id=$1`,requestIDs[1]).Scan(&secondCount);err!=nil{t.Fatal(err)}
	if firstCount!=1||secondCount!=1{t.Fatalf("отвязка одной пары затронула чужие связи: первая заявка=%d, вторая=%d",firstCount,secondCount)}

	if _,err:=taskRepo.Transition(ctx,actor,true,tasks[1].ID,"in_progress","");err!=nil{t.Fatalf("начало работы по задаче первой заявки: %v",err)}
	if _,err:=taskRepo.Transition(ctx,actor,true,tasks[1].ID,"testing","");err!=nil{t.Fatalf("передача задачи первой заявки на тестирование: %v",err)}
	if _,err:=taskRepo.Transition(ctx,actor,true,tasks[1].ID,"successful","");err!=nil{t.Fatalf("завершение задачи первой заявки: %v",err)}
	var firstStatus string
	if err:=appPool.QueryRow(ctx,`SELECT status FROM helpdesk_requests WHERE id=$1`,requestIDs[0]).Scan(&firstStatus);err!=nil{t.Fatal(err)}
	if firstStatus!="completed"{t.Fatalf("заявка не завершилась после успешного выполнения единственной связанной задачи: %s",firstStatus)}

	if _,err:=taskRepo.Transition(ctx,actor,true,tasks[0].ID,"in_progress","");err!=nil{t.Fatalf("начало работы по задаче второй заявки: %v",err)}
	if _,err:=taskRepo.Transition(ctx,actor,true,tasks[0].ID,"testing","");err!=nil{t.Fatalf("передача задачи второй заявки на тестирование: %v",err)}
	if _,err:=taskRepo.Transition(ctx,actor,true,tasks[0].ID,"successful","");err!=nil{t.Fatalf("завершение задачи второй заявки: %v",err)}
	var secondStatus string
	if err:=appPool.QueryRow(ctx,`SELECT status FROM helpdesk_requests WHERE id=$1`,requestIDs[1]).Scan(&secondStatus);err!=nil{t.Fatal(err)}
	if secondStatus!="completed"{t.Fatalf("вторая заявка не завершилась после выполнения связанной задачи: %s",secondStatus)}
}

func TestDirectorReportUpsertOnePerMonthPostgres(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	appPool := openIntegrationAppPool(t)
	firstAuthor := createIntegrationUser(t, pool, ctx)
	secondAuthor := createIntegrationUser(t, pool, ctx)
	month := time.Date(2099, 12, 1, 0, 0, 0, 0, time.UTC)
	if _, err := pool.Exec(ctx, `DELETE FROM director_reports WHERE report_month=$1`, month.Format("2006-01-02")); err != nil {
		t.Fatalf("очистка тестового отчёта: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx:=context.Background()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM director_reports WHERE report_month=$1`, month.Format("2006-01-02"))
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM users WHERE id IN ($1,$2)`, firstAuthor, secondAuthor)
	})

	service := reportsapp.NewService(NewDirectorReportRepository(appPool))
	monthKey := month.Format("2006-01")
	if _, err := service.Save(ctx, monthKey, "Первый вариант", firstAuthor); err != nil {
		t.Fatalf("первое сохранение отчёта: %v", err)
	}
	if _, err := service.Save(ctx, monthKey, "Обновлённый вариант", secondAuthor); err != nil {
		t.Fatalf("обновление отчёта за тот же месяц: %v", err)
	}
	result, err := service.Get(ctx, monthKey)
	if err != nil {
		t.Fatalf("чтение отчёта: %v", err)
	}
	if result.Content != "Обновлённый вариант" {
		t.Fatalf("содержимое отчёта не обновилось: %+v", result)
	}

	var count int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM director_reports WHERE report_month=$1`, month.Format("2006-01-02")).Scan(&count); err != nil {
		t.Fatalf("подсчёт записей отчёта: %v", err)
	}
	var createdBy, updatedBy string
	if err := pool.QueryRow(ctx, `SELECT created_by::text, updated_by::text FROM director_reports WHERE report_month=$1`, month.Format("2006-01-02")).Scan(&createdBy, &updatedBy); err != nil {
		t.Fatalf("чтение авторов отчёта: %v", err)
	}
	if count != 1 || createdBy != firstAuthor || updatedBy != secondAuthor {
		t.Fatalf("должна остаться одна запись с исходным автором и новым редактором: count=%d created_by=%s updated_by=%s", count, createdBy, updatedBy)
	}
	if _, err := service.Save(ctx, monthKey, "", secondAuthor); err != nil { t.Fatalf("очистка текста отчёта: %v", err) }
	emptyResult, err := service.Get(ctx, monthKey)
	if err != nil || emptyResult.Content != "" { t.Fatalf("пустой текст должен сохраняться и загружаться: result=%+v err=%v", emptyResult, err) }
}
