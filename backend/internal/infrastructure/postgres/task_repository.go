package postgres

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	taskapp "defitracker/internal/application/tasks"
	"defitracker/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct{ pool *pgxpool.Pool }

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

const taskSelect = `
	SELECT t.id::text, t.title, t.description, t.type::text, t.status::text,
		t.priority::text, t.created_by::text, t.created_at, t.updated_at,
		t.archived_at, COALESCE(c.cycle_number, 0), c.started_at, c.completed_at, c.testing_at,
		c.planned_start_date, c.planned_due_date,
		CASE WHEN c.started_at IS NULL THEN NULL ELSE to_char(c.started_at AT TIME ZONE 'Europe/Moscow', 'YYYY-MM-DD') END,
		ARRAY(SELECT a.user_id::text FROM task_assignees a WHERE a.task_id = t.id ORDER BY a.user_id)
	FROM tasks t
	LEFT JOIN task_cycles c ON c.task_id = t.id AND c.is_current = TRUE
`

type scanner interface{ Scan(...any) error }

func scanTask(row scanner) (*taskapp.Task, error) {
	t := &taskapp.Task{}
	err := row.Scan(&t.ID, &t.Title, &t.Description, &t.Type, &t.Status,
		&t.Priority, &t.CreatedBy, &t.CreatedAt, &t.UpdatedAt, &t.ArchivedAt,
		&t.CycleNumber, &t.StartedAt, &t.CompletedAt, &t.TestingAt, &t.PlannedStartDate,
		&t.PlannedDueDate, &t.WorkingStartedDate, &t.AssigneeIDs)
	if err != nil { return nil, err }
	return t, nil
}

func (r *TaskRepository) Create(ctx context.Context, actor string, in taskapp.CreateInput) (*taskapp.Task, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin task creation: %w", err) }
	defer tx.Rollback(ctx)

	t := &taskapp.Task{}
	err = tx.QueryRow(ctx, `
		INSERT INTO tasks (title, description, type, status, priority, created_by)
		VALUES ($1, $2, 'standard', 'planned', $3, $4)
		RETURNING id::text, title, description, type::text, status::text,
			priority::text, created_by::text, created_at, updated_at, archived_at
	`, in.Title, in.Description, in.Priority, actor).Scan(
		&t.ID, &t.Title, &t.Description, &t.Type, &t.Status, &t.Priority,
		&t.CreatedBy, &t.CreatedAt, &t.UpdatedAt, &t.ArchivedAt)
	if err != nil { return nil, fmt.Errorf("insert task: %w", err) }

	err = tx.QueryRow(ctx, `
		INSERT INTO task_cycles (task_id, cycle_number, planned_start_date, planned_due_date)
		VALUES ($1, 1, $2, $3)
		RETURNING cycle_number, started_at, completed_at, planned_start_date, planned_due_date
	`, t.ID, in.PlannedStartDate, in.PlannedDueDate).Scan(
		&t.CycleNumber, &t.StartedAt, &t.CompletedAt, &t.PlannedStartDate, &t.PlannedDueDate)
	if err != nil { return nil, fmt.Errorf("create initial task cycle: %w", err) }

	_, err = tx.Exec(ctx, `
		INSERT INTO task_status_history (task_id, cycle_id, previous_status, new_status, changed_by)
		SELECT $1, id, NULL, 'planned', $2 FROM task_cycles
		WHERE task_id = $1 AND is_current = TRUE
	`, t.ID, actor)
	if err != nil { return nil, fmt.Errorf("write initial status: %w", err) }

	addedIDs, err := addAssignees(ctx, tx, t.ID, actor, in.AssigneeIDs)
	if err != nil { return nil, err }
	t.AssigneeIDs = addedIDs
	if err:=linkHelpdeskRequestsTx(ctx,tx,t.ID,actor,in.HelpdeskRequestIDs);err!=nil{return nil,err}
	for _, id := range addedIDs {
		if id == actor { continue }
		_, err = tx.Exec(ctx, `
			INSERT INTO notifications (user_id, task_id, type, title, message)
			VALUES ($1, $2, 'task_assigned', 'Новая задача', $3)
		`, id, t.ID, t.Title)
		if err != nil { return nil, fmt.Errorf("notify assignee: %w", err) }
	}
	if err := writeTaskEvent(ctx, tx, t.ID, nil, actor, "created", nil,
		map[string]any{"title": t.Title, "status": t.Status, "assignee_ids": t.AssigneeIDs}, ""); err != nil {
		return nil, err
	}
	if err := saveTaskVersion(ctx, tx, t, actor); err != nil { return nil, err }
	if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit task creation: %w", err) }
	return t, nil
}

// linkHelpdeskRequestsTx связывает несколько заявок с задачей в той же транзакции.
 // Так создание или редактирование задачи не оставляет частично сохранённые связи.
func linkHelpdeskRequestsTx(ctx context.Context,tx pgx.Tx,taskID,actor string,requestIDs []string)error{
 for _,requestID:=range requestIDs{
  var status,submitterID string
  err:=tx.QueryRow(ctx,`SELECT status::text,submitter_id::text FROM helpdesk_requests WHERE id=$1 FOR UPDATE`,requestID).Scan(&status,&submitterID)
  if errors.Is(err,pgx.ErrNoRows){return taskapp.ErrInvalidInput}
  if err!=nil{return fmt.Errorf("lock Helpdesk request: %w",err)}
  if status!="new"&&status!="under_review"&&status!="deferred"&&status!="accepted"{return taskapp.ErrInvalidTransition}

  var linked bool
  if err:=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM helpdesk_request_tasks WHERE request_id=$1 AND task_id=$2)`,requestID,taskID).Scan(&linked);err!=nil{return err}
  if !linked{
   if _,err:=tx.Exec(ctx,`INSERT INTO helpdesk_request_tasks(request_id,task_id,linked_by) VALUES($1,$2,$3)`,requestID,taskID,actor);err!=nil{return fmt.Errorf("link Helpdesk request to task: %w",err)}
   if _,err:=tx.Exec(ctx,`INSERT INTO helpdesk_request_events(request_id,actor_id,event_type,new_value) VALUES($1,$2,'task_linked',jsonb_build_object('task_id',$3::text))`,requestID,actor,taskID);err!=nil{return err}
  }

  if status=="new"||status=="under_review"||status=="deferred"{
   if _,err:=tx.Exec(ctx,`UPDATE helpdesk_requests SET status='accepted',deferred_until=NULL,next_reminder_at=NULL,accepted_by=$2,updated_at=NOW() WHERE id=$1`,requestID,actor);err!=nil{return err}
   if _,err:=tx.Exec(ctx,`INSERT INTO helpdesk_request_events(request_id,actor_id,event_type,old_value,new_value) VALUES($1,$2,'status_changed',jsonb_build_object('status',$3::text),jsonb_build_object('status','accepted'))`,requestID,actor,status);err!=nil{return err}
   if _,err:=tx.Exec(ctx,`INSERT INTO helpdesk_submitter_notifications(submitter_id,request_id,title,message) VALUES($1,$2,'Заявка принята','На основании заявки создана задача. Заявка автоматически переведена в работу.')`,submitterID,requestID);err!=nil{return err}
   status="accepted"
  }

  if status=="accepted"{
   var pending int
   if err:=tx.QueryRow(ctx,`SELECT COUNT(*) FROM helpdesk_request_tasks l JOIN tasks t ON t.id=l.task_id WHERE l.request_id=$1 AND t.status<>'successful'`,requestID).Scan(&pending);err!=nil{return err}
   if pending==0{
    if _,err:=tx.Exec(ctx,`UPDATE helpdesk_requests SET status='completed',completed_at=NOW(),updated_at=NOW() WHERE id=$1 AND status='accepted'`,requestID);err!=nil{return err}
    if _,err:=tx.Exec(ctx,`INSERT INTO helpdesk_request_events(request_id,actor_id,event_type,old_value,new_value) VALUES($1,$2,'completed_automatically','{"status":"accepted"}'::jsonb,'{"status":"completed"}'::jsonb)`,requestID,actor);err!=nil{return err}
    if _,err:=tx.Exec(ctx,`INSERT INTO helpdesk_submitter_notifications(submitter_id,request_id,title,message) VALUES($1,$2,'Заявка выполнена','Все задачи, связанные с заявкой, успешно завершены.')`,submitterID,requestID);err!=nil{return err}
   }
  }
 }
 return nil
}

func addAssignees(ctx context.Context, tx pgx.Tx, taskID, actor string, ids []string) ([]string, error) {
	added := make([]string, 0, len(ids))
	if len(ids) == 0 { return added, nil }
	rows, err := tx.Query(ctx, `
		INSERT INTO task_assignees (task_id, user_id, assigned_by)
		SELECT $1, u.id, $3 FROM users u
		WHERE u.id = ANY($2::uuid[]) AND u.is_active = TRUE
		ON CONFLICT (task_id, user_id) DO NOTHING
		RETURNING user_id::text
	`, taskID, ids, actor)
	if err != nil { return nil, fmt.Errorf("assign task users: %w", err) }
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil { rows.Close(); return nil, fmt.Errorf("scan new assignee: %w", err) }
		added = append(added, id)
	}
	if err := rows.Err(); err != nil { rows.Close(); return nil, fmt.Errorf("iterate new assignees: %w", err) }
	rows.Close()

	var count int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM users WHERE id = ANY($1::uuid[]) AND is_active = TRUE
	`, ids).Scan(&count); err != nil {
		return nil, fmt.Errorf("validate task assignees: %w", err)
	}
	if count != len(ids) { return nil, taskapp.ErrInvalidInput }
	sort.Strings(added)
	return added, nil
}

func removeAssignees(ctx context.Context, tx pgx.Tx, taskID string, ids []string) ([]string, error) {
	removed := make([]string, 0, len(ids))
	if len(ids) == 0 { return removed, nil }
	rows, err := tx.Query(ctx, `
		DELETE FROM task_assignees
		WHERE task_id = $1 AND user_id = ANY($2::uuid[])
		RETURNING user_id::text
	`, taskID, ids)
	if err != nil { return nil, fmt.Errorf("remove task assignees: %w", err) }
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil { return nil, fmt.Errorf("scan removed assignee: %w", err) }
		removed = append(removed, id)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate removed assignees: %w", err) }
	sort.Strings(removed)
	return removed, nil
}

func (r *TaskRepository) List(ctx context.Context, actor string, admin bool, f taskapp.Filter) (*taskapp.Page, error) {
	var cursorAt *time.Time
	var cursorID any
	if f.Cursor != "" {
		data, err := base64.RawURLEncoding.DecodeString(f.Cursor)
		if err != nil { return nil, taskapp.ErrInvalidInput }
		parts := strings.SplitN(string(data), "|", 2)
		if len(parts) != 2 || !domain.ValidUUID(parts[1]) { return nil, taskapp.ErrInvalidInput }
		parsed, err := time.Parse(time.RFC3339Nano, parts[0])
		if err != nil || parts[1] == "" { return nil, taskapp.ErrInvalidInput }
		cursorAt, cursorID = &parsed, parts[1]
	}
	rows, err := r.pool.Query(ctx, taskSelect+`
		WHERE ($1::uuid IS NOT NULL AND $2::boolean IS NOT NULL)
		AND ($3 = '' OR t.status::text = $3)
		AND ($4 = '' OR t.priority::text = $4)
		AND ($5 = '' OR t.type::text = $5)
		AND ($6 = '' OR to_tsvector('russian', t.title || ' ' || t.description)
			@@ plainto_tsquery('russian', $6))
		AND ($7::uuid IS NULL OR EXISTS (
			SELECT 1 FROM task_assignees af WHERE af.task_id = t.id AND af.user_id = $7
		))
		AND ($8::boolean OR t.archived_at IS NULL)
		AND ($9::timestamptz IS NULL OR (t.created_at, t.id) < ($9, $10::uuid))
		AND ($12::date IS NULL OR t.created_at >= ($12::date::timestamp AT TIME ZONE 'Europe/Moscow'))
		AND ($13::date IS NULL OR t.created_at < (($13::date + 1)::timestamp AT TIME ZONE 'Europe/Moscow'))
		AND ($14::uuid IS NULL OR t.created_by = $14)
		AND (NOT $15::boolean OR (
			c.planned_due_date < (NOW() AT TIME ZONE 'Europe/Moscow')::date
			AND t.status NOT IN ('successful','not_relevant')
		))
		ORDER BY t.created_at DESC, t.id DESC
		LIMIT $11
	`, actor, admin, f.Status, f.Priority, f.Type, f.Search, nullableUUID(f.AssignedTo),
		f.IncludeArchived, cursorAt, cursorID, f.Limit+1,
		f.CreatedFrom, f.CreatedTo, nullableUUID(f.CreatedBy), f.OverdueOnly)
	if err != nil { return nil, fmt.Errorf("list tasks: %w", err) }
	defer rows.Close()

	items := make([]taskapp.Task, 0, f.Limit+1)
	for rows.Next() {
		t, scanErr := scanTask(rows)
		if scanErr != nil { return nil, fmt.Errorf("scan task list: %w", scanErr) }
		items = append(items, *t)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate tasks: %w", err) }
	page := &taskapp.Page{Items: items}
	if len(items) > f.Limit {
		page.HasMore = true
		page.Items = items[:f.Limit]
		last := page.Items[len(page.Items)-1]
		page.NextCursor = base64.RawURLEncoding.EncodeToString([]byte(last.CreatedAt.Format(time.RFC3339Nano)+"|"+last.ID))
	}
	if page.Items == nil { page.Items = []taskapp.Task{} }
	return page, nil
}

func nullableUUID(v string) any { if v == "" { return nil }; return v }

func (r *TaskRepository) Get(ctx context.Context, actor string, admin bool, id string) (*taskapp.Task, error) {
	t, err := scanTask(r.pool.QueryRow(ctx, taskSelect+`
		WHERE t.id = $1 AND ($2::uuid IS NOT NULL AND $3::boolean IS NOT NULL)
	`, id, actor, admin))
	if errors.Is(err, pgx.ErrNoRows) { return nil, taskapp.ErrNotFound }
	if err != nil { return nil, fmt.Errorf("get task: %w", err) }
	return t, nil
}

func (r *TaskRepository) Update(ctx context.Context, actor string, admin bool, id string, in taskapp.UpdateInput) (*taskapp.Task, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin task update: %w", err) }
	defer tx.Rollback(ctx)

	t, err := scanTask(tx.QueryRow(ctx, taskSelect+`
		WHERE t.id = $1 AND ($3::boolean OR t.created_by = $2)
		FOR UPDATE OF t
	`, id, actor, admin))
	if errors.Is(err, pgx.ErrNoRows) { return nil, taskapp.ErrNotFound }
	if err != nil { return nil, fmt.Errorf("load task: %w", err) }

	oldAssigneeIDs := append([]string(nil), t.AssigneeIDs...)
	old := map[string]any{
		"title": t.Title, "description": t.Description, "priority": t.Priority,
		"planned_start_date": t.PlannedStartDate, "planned_due_date": t.PlannedDueDate,
		"assignee_ids": oldAssigneeIDs,
	}
	if in.Title != nil { t.Title = *in.Title }
	if in.Description != nil { t.Description = *in.Description }
	if in.Priority != nil { t.Priority = *in.Priority }
	if in.PlannedStartDate != nil { t.PlannedStartDate = *in.PlannedStartDate }
	if in.PlannedDueDate != nil { t.PlannedDueDate = *in.PlannedDueDate }
	if t.PlannedStartDate != nil && t.PlannedDueDate != nil && t.PlannedDueDate.Before(*t.PlannedStartDate) {
		return nil, taskapp.ErrInvalidInput
	}

	_, err = tx.Exec(ctx, `
		UPDATE tasks SET title=$2, description=$3, priority=$4, updated_at=NOW() WHERE id=$1
	`, id, t.Title, t.Description, t.Priority)
	if err != nil { return nil, fmt.Errorf("update task: %w", err) }
	_, err = tx.Exec(ctx, `
		UPDATE task_cycles SET planned_start_date=$2, planned_due_date=$3
		WHERE task_id=$1 AND is_current=TRUE
	`, id, t.PlannedStartDate, t.PlannedDueDate)
	if err != nil { return nil, fmt.Errorf("update task dates: %w", err) }

	removedIDs, err := removeAssignees(ctx, tx, id, in.RemoveAssigneeIDs)
	if err != nil { return nil, err }
	addedIDs, err := addAssignees(ctx, tx, id, actor, in.AddAssigneeIDs)
	if err != nil { return nil, err }
	if err:=linkHelpdeskRequestsTx(ctx,tx,id,actor,in.AddHelpdeskRequestIDs);err!=nil{return nil,err}
	for _, assigneeID := range addedIDs {
		if assigneeID == actor { continue }
		_, err = tx.Exec(ctx, `
			INSERT INTO notifications (user_id, task_id, type, title, message)
			VALUES ($1, $2, 'task_assigned', 'Вас назначили на задачу', $3)
		`, assigneeID, id, t.Title)
		if err != nil { return nil, fmt.Errorf("notify newly assigned user: %w", err) }
	}
	newAssigneeIDs := make([]string, 0, len(oldAssigneeIDs)+len(addedIDs))
	removedSet := make(map[string]bool, len(removedIDs))
	for _, id := range removedIDs { removedSet[id] = true }
	for _, id := range oldAssigneeIDs { if !removedSet[id] { newAssigneeIDs = append(newAssigneeIDs, id) } }
	newAssigneeIDs = append(newAssigneeIDs, addedIDs...)
	sort.Strings(newAssigneeIDs)
	newValue := map[string]any{
		"title": t.Title, "description": t.Description, "priority": t.Priority,
		"planned_start_date": t.PlannedStartDate, "planned_due_date": t.PlannedDueDate,
		"assignee_ids": newAssigneeIDs,
		"added_assignee_ids": addedIDs,
		"removed_assignee_ids": removedIDs,
	}
	if err := writeTaskEvent(ctx, tx, id, nil, actor, "updated", old, newValue, ""); err != nil { return nil, err }

	t, err = scanTask(tx.QueryRow(ctx, taskSelect+` WHERE t.id=$1 `, id))
	if err != nil { return nil, fmt.Errorf("reload task: %w", err) }
	if err := saveTaskVersion(ctx, tx, t, actor); err != nil { return nil, err }
	if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit task update: %w", err) }
	return t, nil
}

func (r *TaskRepository) Transition(ctx context.Context, actor string, admin bool, id, next, reason string) (*taskapp.Task, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin status transition: %w", err) }
	defer tx.Rollback(ctx)
	t, err := scanTask(tx.QueryRow(ctx, taskSelect+`
		WHERE t.id=$1 AND ($3::boolean OR
			EXISTS (SELECT 1 FROM task_assignees a WHERE a.task_id=t.id AND a.user_id=$2))
		FOR UPDATE OF t
	`, id, actor, admin))
	if errors.Is(err, pgx.ErrNoRows) { return nil, taskapp.ErrNotFound }
	if err != nil { return nil, fmt.Errorf("lock task: %w", err) }
	if t.Status == next { return t, nil }
	if !taskapp.CanTransition(t.Status, next) { return nil, taskapp.ErrInvalidTransition }
	if (next == "not_relevant" || t.Status == "successful") && strings.TrimSpace(reason) == "" {
		return nil, taskapp.ErrReasonRequired
	}

	var cycleID string
	err = tx.QueryRow(ctx, `
		SELECT id::text FROM task_cycles WHERE task_id=$1 AND is_current=TRUE FOR UPDATE
	`, id).Scan(&cycleID)
	if err != nil { return nil, fmt.Errorf("lock task cycle: %w", err) }

	if t.Status == "successful" {
		_, err = tx.Exec(ctx, `
			UPDATE task_cycles SET is_current=FALSE, completed_at=COALESCE(completed_at,NOW()) WHERE id=$1
		`, cycleID)
		if err != nil { return nil, fmt.Errorf("close previous cycle: %w", err) }
		var number int
		err = tx.QueryRow(ctx, ` SELECT COALESCE(MAX(cycle_number),0)+1 FROM task_cycles WHERE task_id=$1 `, id).Scan(&number)
		if err != nil { return nil, fmt.Errorf("next cycle number: %w", err) }
		err = tx.QueryRow(ctx, `
			INSERT INTO task_cycles (task_id,cycle_number,started_at,rework_reason)
			VALUES ($1,$2,NOW(),$3) RETURNING id::text
		`, id, number, reason).Scan(&cycleID)
		if err != nil { return nil, fmt.Errorf("create rework cycle: %w", err) }
	} else if next == "in_progress" {
		_, err = tx.Exec(ctx, `
			UPDATE task_cycles SET started_at=COALESCE(started_at,NOW()) WHERE id=$1
		`, cycleID)
		if err != nil { return nil, fmt.Errorf("record actual work start: %w", err) }
	}
	if next == "testing" {
		_, err = tx.Exec(ctx, `UPDATE task_cycles SET testing_at=NOW() WHERE id=$1`, cycleID)
		if err != nil { return nil, fmt.Errorf("запись даты передачи на тестирование: %w", err) }
	}
	if next == "successful" || next == "not_relevant" {
		_, err = tx.Exec(ctx, ` UPDATE task_cycles SET completed_at=NOW() WHERE id=$1 `, cycleID)
		if err != nil { return nil, fmt.Errorf("complete task cycle: %w", err) }
	}
	_, err = tx.Exec(ctx, ` UPDATE tasks SET status=$2,updated_at=NOW() WHERE id=$1 `, id, next)
	if err != nil { return nil, fmt.Errorf("change task status: %w", err) }
	_, err = tx.Exec(ctx, `
		INSERT INTO task_status_history (task_id,cycle_id,previous_status,new_status,changed_by,reason)
		VALUES ($1,$2,$3,$4,$5,NULLIF($6,''))
	`, id, cycleID, t.Status, next, actor, reason)
	if err != nil { return nil, fmt.Errorf("write status history: %w", err) }
	if err := writeTaskEvent(ctx, tx, id, &cycleID, actor, "status_changed",
		map[string]any{"status": t.Status}, map[string]any{"status": next}, reason); err != nil { return nil, err }
	_, err = tx.Exec(ctx, `
		INSERT INTO notifications (user_id,task_id,type,title,message)
		SELECT recipients.user_id,$1,'task_status_changed','Изменился статус задачи',$3
		FROM (
			SELECT created_by AS user_id FROM tasks WHERE id=$1
			UNION SELECT user_id FROM task_assignees WHERE task_id=$1
		) recipients WHERE recipients.user_id<>$2
	`, id, actor, t.Title+" — "+next)
	if err != nil { return nil, fmt.Errorf("notify status change: %w", err) }
	t, err = scanTask(tx.QueryRow(ctx, taskSelect+" WHERE t.id=$1", id))
	if err != nil { return nil, fmt.Errorf("reload task after transition: %w", err) }
	if err := saveTaskVersion(ctx, tx, t, actor); err != nil { return nil, err }
	if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit status transition: %w", err) }
	return t, nil
}

func (r *TaskRepository) Archive(ctx context.Context, actor string, admin bool, id string, archived bool) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil { return fmt.Errorf("begin task archive: %w", err) }
	defer tx.Rollback(ctx)

	t, err := scanTask(tx.QueryRow(ctx, taskSelect+`
		WHERE t.id=$1 AND ($3::boolean OR t.created_by=$2)
		FOR UPDATE OF t
	`, id, actor, admin))
	if errors.Is(err, pgx.ErrNoRows) { return taskapp.ErrNotFound }
	if err != nil { return fmt.Errorf("lock task for archive: %w", err) }
	if (t.ArchivedAt != nil) == archived {
		return tx.Commit(ctx)
	}
	_, err = tx.Exec(ctx, `
		UPDATE tasks SET archived_at=CASE WHEN $2 THEN NOW() ELSE NULL END,
			updated_at=NOW() WHERE id=$1
	`, id, archived)
	if err != nil { return fmt.Errorf("archive task: %w", err) }
	event := "unarchived"
	if archived { event = "archived" }
	if err := writeTaskEvent(ctx, tx, id, nil, actor, event,
		map[string]any{"archived": !archived}, map[string]any{"archived": archived}, ""); err != nil { return err }
	t, err = scanTask(tx.QueryRow(ctx, taskSelect+` WHERE t.id=$1 `, id))
	if err != nil { return fmt.Errorf("reload archived task: %w", err) }
	if err := saveTaskVersion(ctx, tx, t, actor); err != nil { return err }
	if err := tx.Commit(ctx); err != nil { return fmt.Errorf("commit task archive: %w", err) }
	return nil
}

func (r *TaskRepository) History(ctx context.Context, actor string, admin bool, id string, limit int, cursor string) (*taskapp.HistoryPage, error) {
	cursorAt, cursorID, err := decodeTaskCursor(cursor)
	if err != nil { return nil, taskapp.ErrInvalidInput }
	rows, err := r.pool.Query(ctx, `
		SELECT e.id::text,e.event_type,COALESCE(e.old_value::text,''),COALESCE(e.new_value::text,''),
			COALESCE(e.reason,''),e.actor_id::text,e.created_at,COALESCE(concat_ws(' ',u.last_name,u.first_name),'')
		FROM task_events e LEFT JOIN users u ON u.id=e.actor_id
		WHERE e.task_id=$1
			AND EXISTS (SELECT 1 FROM tasks t WHERE t.id=$1 AND ($2::uuid IS NOT NULL AND $3::boolean IS NOT NULL))
			AND ($4::timestamptz IS NULL OR (e.created_at,e.id)<($4,$5::uuid))
		ORDER BY e.created_at DESC,e.id DESC LIMIT $6
	`, id, actor, admin, cursorAt, cursorID, limit+1)
	if err != nil { return nil, fmt.Errorf("list task history: %w", err) }
	defer rows.Close()

	items := make([]taskapp.HistoryItem,0,limit+1)
	for rows.Next() {
		var item taskapp.HistoryItem
		var actorID *string
		if err := rows.Scan(&item.ID,&item.Type,&item.OldValue,&item.NewValue,&item.Reason,&actorID,&item.CreatedAt,&item.ActorName); err != nil {
			return nil, fmt.Errorf("scan task history: %w", err)
		}
		item.ActorID=actorID
		items=append(items,item)
	}
	if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate task history: %w",err)}
	if len(items)==0 {
		if _,err:=r.Get(ctx,actor,admin,id);err!=nil{return nil,err}
	}
	page:=&taskapp.HistoryPage{Items:items}
	if len(items)>limit {
		page.HasMore=true
		page.Items=items[:limit]
		last:=page.Items[len(page.Items)-1]
		page.NextCursor=encodeTaskCursor(last.CreatedAt,last.ID)
	}
	if page.Items==nil{page.Items=[]taskapp.HistoryItem{}}
	return page,nil
}

func (r *TaskRepository) ListComments(ctx context.Context, actor string, admin bool, id string, limit int, cursor string) (*taskapp.CommentPage,error) {
	cursorAt,cursorID,err:=decodeTaskCursor(cursor)
	if err!=nil{return nil,taskapp.ErrInvalidInput}
	rows,err:=r.pool.Query(ctx,`
		SELECT c.id::text,c.task_id::text,c.author_id::text,c.content,c.created_at,c.updated_at
		FROM task_comments c
		WHERE c.task_id=$1 AND EXISTS (
			SELECT 1 FROM tasks t WHERE t.id=$1 AND ($2::uuid IS NOT NULL AND $3::boolean IS NOT NULL))
			AND ($4::timestamptz IS NULL OR (c.created_at,c.id)<($4,$5::uuid))
		ORDER BY c.created_at DESC,c.id DESC LIMIT $6
	`,id,actor,admin,cursorAt,cursorID,limit+1)
	if err!=nil{return nil,fmt.Errorf("list comments: %w",err)}
	defer rows.Close()
	items:=make([]taskapp.Comment,0,limit+1)
	for rows.Next(){
		var comment taskapp.Comment
		if err:=rows.Scan(&comment.ID,&comment.TaskID,&comment.AuthorID,&comment.Content,&comment.CreatedAt,&comment.UpdatedAt);err!=nil{
			return nil,fmt.Errorf("scan comment: %w",err)
		}
		items=append(items,comment)
	}
	if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate comments: %w",err)}
	if len(items)==0{if _,err:=r.Get(ctx,actor,admin,id);err!=nil{return nil,err}}
	page:=&taskapp.CommentPage{Items:items}
	if len(items)>limit{
		page.HasMore=true
		page.Items=items[:limit]
		last:=page.Items[len(page.Items)-1]
		page.NextCursor=encodeTaskCursor(last.CreatedAt,last.ID)
	}
	if page.Items==nil{page.Items=[]taskapp.Comment{}}
	return page,nil
}

func decodeTaskCursor(cursor string)(*time.Time,any,error){
	if cursor==""{return nil,nil,nil}
	data,err:=base64.RawURLEncoding.DecodeString(cursor)
	if err!=nil{return nil,nil,err}
	parts:=strings.SplitN(string(data),"|",2)
	if len(parts)!=2||!domain.ValidUUID(parts[1]){return nil,nil,fmt.Errorf("invalid cursor")}
	parsed,err:=time.Parse(time.RFC3339Nano,parts[0])
	if err!=nil{return nil,nil,err}
	return &parsed,parts[1],nil
}

func encodeTaskCursor(at time.Time,id string)string{
	return base64.RawURLEncoding.EncodeToString([]byte(at.Format(time.RFC3339Nano)+"|"+id))
}

func (r *TaskRepository) HistoryReport(ctx context.Context, actor string, admin bool, f taskapp.HistoryReportFilter) (*taskapp.HistoryReportPage, error) {
 cursorAt,cursorID,err:=decodeTaskCursor(f.Cursor)
 if err!=nil{return nil,taskapp.ErrInvalidInput}
 rows,err:=r.pool.Query(ctx,`
  SELECT e.id::text,e.task_id::text,t.title,e.event_type,
   COALESCE(e.old_value::text,''),COALESCE(e.new_value::text,''),COALESCE(e.reason,''),
   e.actor_id::text,COALESCE(u.first_name,''),COALESCE(u.last_name,''),e.created_at,
   COALESCE(duration.status,''),duration.duration_seconds
  FROM task_events e
  JOIN tasks t ON t.id=e.task_id
  LEFT JOIN users u ON u.id=e.actor_id
  LEFT JOIN LATERAL (
   SELECT timeline.new_status::text AS status,timeline.duration_seconds
   FROM (
    SELECT h.task_id,h.cycle_id,h.created_at,h.previous_status,h.new_status,
     EXTRACT(EPOCH FROM (COALESCE(
      LEAD(h.created_at) OVER (PARTITION BY h.task_id ORDER BY h.created_at,h.id),
      NOW()
     )-h.created_at))::bigint AS duration_seconds
    FROM task_status_history h
    WHERE h.task_id=e.task_id
   ) timeline
   WHERE timeline.created_at=e.created_at
    AND ((e.event_type='created' AND timeline.previous_status IS NULL)
     OR (e.event_type='status_changed' AND timeline.cycle_id=e.cycle_id))
   LIMIT 1
  ) duration ON TRUE
  WHERE ($1::uuid IS NOT NULL AND $2::boolean IS NOT NULL)
   -- Участники команды видят историю всех активных задач; архив целиком доступен администратору.
   AND ($2::boolean OR t.archived_at IS NULL)
   AND ($3::date IS NULL OR e.created_at >= ($3::date::timestamp AT TIME ZONE 'Europe/Moscow'))
   AND ($4::date IS NULL OR e.created_at < (($4::date + 1)::timestamp AT TIME ZONE 'Europe/Moscow'))
   AND ($5::uuid IS NULL OR e.actor_id=$5)
   AND ($6::uuid IS NULL OR e.task_id=$6)
   AND ($7='' OR e.event_type=$7)
   AND ($8::timestamptz IS NULL OR (e.created_at,e.id)<($8,$9::uuid))
  ORDER BY e.created_at DESC,e.id DESC LIMIT $10
 `,actor,admin,f.From,f.To,nullableUUID(f.ActorID),nullableUUID(f.TaskID),f.EventType,cursorAt,cursorID,f.Limit+1)
 if err!=nil{return nil,fmt.Errorf("list report history: %w",err)}
 defer rows.Close()
 items:=make([]taskapp.HistoryReportItem,0,f.Limit+1)
 for rows.Next(){
  var item taskapp.HistoryReportItem
  var duration pgtype.Int8
  if err:=rows.Scan(&item.ID,&item.TaskID,&item.TaskTitle,&item.EventType,&item.OldValue,&item.NewValue,&item.Reason,&item.ActorID,&item.ActorFirstName,&item.ActorLastName,&item.CreatedAt,&item.Status,&duration);err!=nil{
   return nil,fmt.Errorf("scan report history: %w",err)
  }
  if duration.Valid { value:=duration.Int64; item.DurationSeconds=&value }
  items=append(items,item)
 }
 if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate report history: %w",err)}
 page:=&taskapp.HistoryReportPage{Items:items}
 if len(items)>f.Limit{
  page.HasMore=true
  page.Items=items[:f.Limit]
  last:=page.Items[len(page.Items)-1]
  page.NextCursor=encodeTaskCursor(last.CreatedAt,last.ID)
 }
 if page.Items==nil{page.Items=[]taskapp.HistoryReportItem{}}
 return page,nil
}

func (r *TaskRepository) AddComment(ctx context.Context, actor string, admin bool, id, content string) (*taskapp.Comment,error) {
	tx,err:=r.pool.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin comment creation: %w",err)}
	defer tx.Rollback(ctx)
	if !canAccessTask(ctx,tx,actor,admin,id){return nil,taskapp.ErrNotFound}
	var c taskapp.Comment
	err=tx.QueryRow(ctx,`
		INSERT INTO task_comments(task_id,author_id,content) VALUES($1,$2,$3)
		RETURNING id::text,task_id::text,author_id::text,content,created_at,updated_at
	`,id,actor,content).Scan(&c.ID,&c.TaskID,&c.AuthorID,&c.Content,&c.CreatedAt,&c.UpdatedAt)
	if err!=nil{return nil,fmt.Errorf("insert comment: %w",err)}
	if err:=writeTaskEvent(ctx,tx,id,nil,actor,"comment_added",nil,map[string]any{"comment_id":c.ID},"");err!=nil{return nil,err}
	if err:=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit comment: %w",err)}
	return &c,nil
}

func (r *TaskRepository) EditComment(ctx context.Context, actor string, admin bool, id, content string) (*taskapp.Comment,error) {
	tx,err:=r.pool.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin comment edit: %w",err)}
	defer tx.Rollback(ctx)
	var c taskapp.Comment
	var previous string
	err=tx.QueryRow(ctx,`
		SELECT id::text,task_id::text,author_id::text,content,created_at,updated_at
		FROM task_comments WHERE id=$1 FOR UPDATE
	`,id).Scan(&c.ID,&c.TaskID,&c.AuthorID,&previous,&c.CreatedAt,&c.UpdatedAt)
	if errors.Is(err,pgx.ErrNoRows){return nil,taskapp.ErrNotFound}
	if err!=nil{return nil,fmt.Errorf("load comment: %w",err)}
	if !canAccessTask(ctx, tx, actor, admin, c.TaskID) { return nil, taskapp.ErrNotFound }
	if c.AuthorID!=actor && !admin{return nil,taskapp.ErrForbidden}
	_,err=tx.Exec(ctx,` INSERT INTO task_comment_versions(comment_id,previous_content,changed_by) VALUES($1,$2,$3) `,id,previous,actor)
	if err!=nil{return nil,fmt.Errorf("save comment version: %w",err)}
	err=tx.QueryRow(ctx,`
		UPDATE task_comments SET content=$2,updated_at=NOW() WHERE id=$1 RETURNING content,updated_at
	`,id,content).Scan(&c.Content,&c.UpdatedAt)
	if err!=nil{return nil,fmt.Errorf("update comment: %w",err)}
	if err:=writeTaskEvent(ctx,tx,c.TaskID,nil,actor,"comment_edited",map[string]any{"comment_id":id},map[string]any{"comment_id":id},"");err!=nil{return nil,err}
	if err:=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit comment edit: %w",err)}
	return &c,nil
}

type eventExec interface {
	Exec(context.Context,string,...any)(pgconn.CommandTag,error)
}

func writeTaskEvent(ctx context.Context, db eventExec, taskID string, cycleID *string, actor, event string, oldValue,newValue any, reason string) error {
	oldJSON,err:=json.Marshal(oldValue);if err!=nil{return fmt.Errorf("marshal old value: %w",err)}
	newJSON,err:=json.Marshal(newValue);if err!=nil{return fmt.Errorf("marshal new value: %w",err)}
	_,err=db.Exec(ctx,`
		INSERT INTO task_events(task_id,cycle_id,actor_id,event_type,old_value,new_value,reason)
		VALUES($1,$2,$3,$4,$5::jsonb,$6::jsonb,NULLIF($7,''))
	`,taskID,cycleID,actor,event,nullableJSON(oldValue,oldJSON),nullableJSON(newValue,newJSON),reason)
	if err!=nil{return fmt.Errorf("write task event: %w",err)}
	return nil
}

func nullableJSON(value any,data []byte) any { if value==nil{return nil};return data }

func saveTaskVersion(ctx context.Context, tx pgx.Tx, t *taskapp.Task, actor string) error {
	data,err:=json.Marshal(t);if err!=nil{return fmt.Errorf("marshal task snapshot: %w",err)}
	var number int
	err=tx.QueryRow(ctx,` SELECT COALESCE(MAX(version_number),0)+1 FROM task_versions WHERE task_id=$1 `,t.ID).Scan(&number)
	if err!=nil{return fmt.Errorf("get task version number: %w",err)}
	_,err=tx.Exec(ctx,`
		INSERT INTO task_versions(task_id,version_number,snapshot,changed_by) VALUES($1,$2,$3::jsonb,$4)
	`,t.ID,number,data,actor)
	if err!=nil{return fmt.Errorf("save task snapshot: %w",err)}
	return nil
}

func canAccessTask(ctx context.Context, tx pgx.Tx, actor string, admin bool, id string) bool {
	var allowed bool
	err:=tx.QueryRow(ctx,`
		SELECT EXISTS(SELECT 1 FROM tasks t WHERE t.id=$1 AND ($2::uuid IS NOT NULL AND $3::boolean IS NOT NULL))
	`,id,actor,admin).Scan(&allowed)
	return err==nil && allowed
}
