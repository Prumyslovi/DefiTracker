package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	recapp "defitracker/internal/application/recurrence"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RecurrenceRepository struct{ pool *pgxpool.Pool }

func NewRecurrenceRepository(pool *pgxpool.Pool) *RecurrenceRepository {
	return &RecurrenceRepository{pool: pool}
}

const seriesSelect = `
	SELECT s.id::text, s.title, s.description, s.responsible_id::text,
		s.interval_value, s.interval_unit, s.next_due_date, s.status::text,
		s.created_by::text, s.created_at, s.updated_at, s.reminder_days_before,
		ARRAY(SELECT a.user_id::text FROM regular_series_assignees a
			WHERE a.series_id = s.id ORDER BY a.user_id)
	FROM regular_series s
`

type seriesScanner interface{ Scan(...any) error }

func scanSeries(row seriesScanner) (*recapp.Series, error) {
	s := &recapp.Series{}
	err := row.Scan(
		&s.ID, &s.Title, &s.Description, &s.ResponsibleID,
		&s.IntervalValue, &s.IntervalUnit, &s.NextDueDate, &s.Status,
		&s.CreatedBy, &s.CreatedAt, &s.UpdatedAt, &s.ReminderDaysBefore, &s.AssigneeIDs,
	)
	if err != nil { return nil, err }
	return s, nil
}

func (r *RecurrenceRepository) Create(ctx context.Context, actor string, in recapp.CreateInput) (*recapp.Series, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin recurring series creation: %w", err) }
	defer tx.Rollback(ctx)

	s := &recapp.Series{}
	err = tx.QueryRow(ctx, `
		INSERT INTO regular_series
			(title, description, responsible_id, interval_value, interval_unit, next_due_date, created_by, reminder_days_before)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id::text, title, description, responsible_id::text, interval_value,
			interval_unit, next_due_date, status::text, created_by::text, created_at, updated_at
	`, in.Title, in.Description, in.ResponsibleID, in.IntervalValue,
		in.IntervalUnit, in.NextDueDate, actor, in.ReminderDaysBefore).Scan(
		&s.ID, &s.Title, &s.Description, &s.ResponsibleID, &s.IntervalValue,
		&s.IntervalUnit, &s.NextDueDate, &s.Status, &s.CreatedBy, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil { return nil, fmt.Errorf("insert recurring series: %w", err) }
	s.ReminderDaysBefore = in.ReminderDaysBefore

	ids := uniqueIDs(append([]string{in.ResponsibleID}, in.AssigneeIDs...))
	_, err = tx.Exec(ctx, `
		INSERT INTO regular_series_assignees (series_id, user_id)
		SELECT $1, u.id FROM users u
		WHERE u.id = ANY($2::uuid[]) AND u.is_active = TRUE
		ON CONFLICT (series_id, user_id) DO NOTHING
	`, s.ID, ids)
	if err != nil { return nil, fmt.Errorf("assign recurring series users: %w", err) }

	var activeCount int
	err = tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM users WHERE id = ANY($1::uuid[]) AND is_active = TRUE
	`, ids).Scan(&activeCount)
	if err != nil { return nil, fmt.Errorf("validate recurring assignees: %w", err) }
	if activeCount != len(ids) { return nil, recapp.ErrInvalidInput }

	s.AssigneeIDs = ids
	if err := writeSeriesEvent(ctx, tx, s.ID, actor, "created", nil, s); err != nil { return nil, err }
	if err := saveSeriesVersion(ctx, tx, s, actor); err != nil { return nil, err }
	if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit recurring series: %w", err) }
	return s, nil
}

func uniqueIDs(values []string) []string {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v != "" && !seen[v] { seen[v] = true; out = append(out, v) }
	}
	return out
}

func (r *RecurrenceRepository) List(ctx context.Context, actor string, admin bool, limit int) ([]recapp.Series, error) {
	rows, err := r.pool.Query(ctx, seriesSelect+`
		WHERE $2::boolean OR s.created_by = $1 OR s.responsible_id = $1 OR
			EXISTS (SELECT 1 FROM regular_series_assignees a
				WHERE a.series_id = s.id AND a.user_id = $1)
		ORDER BY s.next_due_date, s.id LIMIT $3
	`, actor, admin, limit)
	if err != nil { return nil, fmt.Errorf("list recurring series: %w", err) }
	defer rows.Close()

	result := make([]recapp.Series, 0, limit)
	for rows.Next() {
		s, err := scanSeries(rows)
		if err != nil { return nil, fmt.Errorf("scan recurring series: %w", err) }
		result = append(result, *s)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate recurring series: %w", err) }
	return result, nil
}

func (r *RecurrenceRepository) UpdateStatus(ctx context.Context, actor string, admin bool, id, status string) (*recapp.Series, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin recurring status update: %w", err) }
	defer tx.Rollback(ctx)

	s, err := scanSeries(tx.QueryRow(ctx, seriesSelect+`
		WHERE s.id = $1 AND ($3::boolean OR s.created_by = $2 OR s.responsible_id = $2)
		FOR UPDATE OF s
	`, id, actor, admin))
	if errors.Is(err, pgx.ErrNoRows) { return nil, recapp.ErrNotFound }
	if err != nil { return nil, fmt.Errorf("lock recurring series: %w", err) }
	if s.Status == "stopped" && status != "stopped" { return nil, recapp.ErrInvalidInput }
	if s.Status == status {
		if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit unchanged recurring status: %w", err) }
		return s, nil
	}

	oldStatus := s.Status
	_, err = tx.Exec(ctx, `
		UPDATE regular_series SET status = $2, updated_at = NOW() WHERE id = $1
	`, id, status)
	if err != nil { return nil, fmt.Errorf("update recurring status: %w", err) }
	s.Status = status

	if err := writeSeriesEvent(ctx, tx, id, actor, "status_changed",
		map[string]any{"status": oldStatus}, map[string]any{"status": status}); err != nil { return nil, err }
	if err := saveSeriesVersion(ctx, tx, s, actor); err != nil { return nil, err }
	if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit recurring status: %w", err) }
	return s, nil
}

func (r *RecurrenceRepository) DecideContinuation(ctx context.Context, actor string, admin bool, occurrenceID, decision string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil { return fmt.Errorf("begin continuation decision: %w", err) }
	defer tx.Rollback(ctx)

	var seriesID, taskID, createdBy, responsibleID, unit, continuation, taskStatus string
	var value, period int
	var dueDate time.Time
	err = tx.QueryRow(ctx, `
		SELECT o.series_id::text, o.task_id::text, s.created_by::text, s.responsible_id::text,
			s.interval_value, s.interval_unit, o.period_due, o.period_number,
			o.continuation::text, t.status::text
		FROM regular_occurrences o
		JOIN regular_series s ON s.id = o.series_id
		JOIN tasks t ON t.id = o.task_id
		WHERE o.id = $1
		FOR UPDATE OF o, s
	`, occurrenceID).Scan(
		&seriesID, &taskID, &createdBy, &responsibleID, &value,
		&unit, &dueDate, &period, &continuation, &taskStatus,
	)
	if errors.Is(err, pgx.ErrNoRows) { return recapp.ErrNotFound }
	if err != nil { return fmt.Errorf("load recurring occurrence: %w", err) }

	if !admin && actor != createdBy && actor != responsibleID {
		var allowed bool
		err = tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM regular_series_assignees WHERE series_id = $1 AND user_id = $2)
		`, seriesID, actor).Scan(&allowed)
		if err != nil { return fmt.Errorf("check recurring series access: %w", err) }
		if !allowed { return recapp.ErrForbidden }
	}
	if continuation != "pending" { return recapp.ErrInvalidInput }
	if taskStatus != "successful" && taskStatus != "not_relevant" { return recapp.ErrOccurrenceNotReady }
	if taskStatus == "not_relevant" && decision == "continued" { return recapp.ErrInvalidInput }

	if decision == "continued" {
		next := recapp.NextDueDate(dueDate, value, unit)
		if _, err := tx.Exec(ctx, `
			UPDATE regular_series SET next_due_date = $2, updated_at = NOW()
			WHERE id = $1
		`, seriesID, next); err != nil {
			return fmt.Errorf("advance recurring schedule: %w", err)
		}
	} else {
		if _, err := tx.Exec(ctx, `
			UPDATE regular_series SET status = 'paused', updated_at = NOW() WHERE id = $1
		`, seriesID); err != nil {
			return fmt.Errorf("pause recurring schedule: %w", err)
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE regular_occurrences SET continuation = $2 WHERE id = $1
	`, occurrenceID, decision); err != nil {
		return fmt.Errorf("save recurring continuation decision: %w", err)
	}
	if err := writeSeriesEvent(ctx, tx, seriesID, actor, "continuation_"+decision,
		map[string]any{"period_number": period}, map[string]any{"task_id": taskID}); err != nil { return err }

	if _, err := tx.Exec(ctx, `
		INSERT INTO notifications (user_id, task_id, type, title, message)
		SELECT a.user_id, $1, 'regular_continuation', 'Решение по повторяющейся задаче', $2
		FROM regular_series_assignees a
		WHERE a.series_id = $3 AND a.user_id <> $4
	`, taskID, decision, seriesID, actor); err != nil {
		return fmt.Errorf("notify recurring continuation: %w", err)
	}
	if err := tx.Commit(ctx); err != nil { return fmt.Errorf("commit continuation decision: %w", err) }
	return nil
}

func (r *RecurrenceRepository) ListOccurrences(ctx context.Context, actor string, admin bool, seriesID string, limit int) ([]recapp.Occurrence, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT o.id::text, o.series_id::text, o.task_id::text, o.period_number,
			o.period_start, o.period_due, o.continuation::text, o.created_at
		FROM regular_occurrences o
		WHERE o.series_id = $1 AND EXISTS (
			SELECT 1 FROM regular_series s WHERE s.id = o.series_id AND
				($3::boolean OR s.created_by = $2 OR s.responsible_id = $2 OR
					EXISTS (SELECT 1 FROM regular_series_assignees a
						WHERE a.series_id = s.id AND a.user_id = $2))
		)
		ORDER BY o.period_number DESC LIMIT $4
	`, seriesID, actor, admin, limit)
	if err != nil { return nil, fmt.Errorf("list recurring occurrences: %w", err) }
	defer rows.Close()

	result := make([]recapp.Occurrence, 0, limit)
	for rows.Next() {
		var o recapp.Occurrence
		if err := rows.Scan(&o.ID, &o.SeriesID, &o.TaskID, &o.PeriodNumber,
			&o.PeriodStart, &o.PeriodDue, &o.Continuation, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan occurrence: %w", err)
		}
		result = append(result, o)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate occurrences: %w", err) }

	if len(result) == 0 {
		var allowed bool
		err := r.pool.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM regular_series s WHERE s.id = $1 AND
				($3::boolean OR s.created_by = $2 OR s.responsible_id = $2 OR
					EXISTS (SELECT 1 FROM regular_series_assignees a
						WHERE a.series_id = s.id AND a.user_id = $2)))
		`, seriesID, actor, admin).Scan(&allowed)
		if err != nil { return nil, fmt.Errorf("check recurring series: %w", err) }
		if !allowed { return nil, recapp.ErrNotFound }
	}
	return result, nil
}

// ProcessDue обрабатывает ограниченную пачку и пропускает заблокированные другими воркерами серии.
func (r *RecurrenceRepository) ProcessDue(ctx context.Context, limit int) (int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil { return 0, fmt.Errorf("begin due recurring tasks: %w", err) }
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT s.id::text, s.title, s.description, s.responsible_id::text,
			s.interval_value, s.interval_unit, s.next_due_date, s.status::text,
			s.created_by::text, s.created_at, s.updated_at, s.reminder_days_before,
			ARRAY(SELECT a.user_id::text FROM regular_series_assignees a WHERE a.series_id = s.id)
		FROM regular_series s
		WHERE s.status = 'active' AND s.next_due_date <= (NOW() AT TIME ZONE 'Europe/Moscow')::date
			AND NOT EXISTS (SELECT 1 FROM regular_occurrences o
				WHERE o.series_id = s.id AND o.continuation = 'pending')
		ORDER BY s.next_due_date, s.id
		LIMIT $1
		FOR UPDATE OF s SKIP LOCKED
	`, limit)
	if err != nil { return 0, fmt.Errorf("select due recurring series: %w", err) }

	series := make([]recapp.Series, 0, limit)
	for rows.Next() {
		s, err := scanSeries(rows)
		if err != nil { rows.Close(); return 0, fmt.Errorf("scan due recurring series: %w", err) }
		series = append(series, *s)
	}
	if err := rows.Err(); err != nil { rows.Close(); return 0, fmt.Errorf("iterate due recurring series: %w", err) }
	rows.Close()

	created := 0
	for _, s := range series {
		var active bool
		err := tx.QueryRow(ctx, ` SELECT is_active FROM users WHERE id = $1 `, s.ResponsibleID).Scan(&active)
		if err != nil { return created, fmt.Errorf("check recurring responsible: %w", err) }
		if !active {
			if _, err := tx.Exec(ctx, `
				UPDATE regular_series SET status = 'paused', updated_at = NOW() WHERE id = $1
			`, s.ID); err != nil {
				return created, fmt.Errorf("pause series with inactive responsible: %w", err)
			}
			if err := writeSeriesEvent(ctx, tx, s.ID, s.CreatedBy, "paused_inactive_responsible", nil, nil); err != nil { return created, err }
			continue
		}

		var periodNumber int
		err = tx.QueryRow(ctx, `
			SELECT COALESCE(MAX(period_number), 0) + 1 FROM regular_occurrences WHERE series_id = $1
		`, s.ID).Scan(&periodNumber)
		if err != nil { return created, fmt.Errorf("get next occurrence number: %w", err) }

		var previousOccurrenceID *string
		err = tx.QueryRow(ctx, `
			SELECT id::text FROM regular_occurrences
			WHERE series_id = $1 ORDER BY period_number DESC LIMIT 1
		`, s.ID).Scan(&previousOccurrenceID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return created, fmt.Errorf("get previous occurrence: %w", err)
		}

		periodStart := s.NextDueDate
		switch s.IntervalUnit {
		case "day": periodStart = periodStart.AddDate(0, 0, -s.IntervalValue)
		case "week": periodStart = periodStart.AddDate(0, 0, -s.IntervalValue*7)
		case "month": periodStart = recapp.NextDueDate(periodStart, -s.IntervalValue, "month")
		case "year": periodStart = recapp.NextDueDate(periodStart, -s.IntervalValue, "year")
		}

		var taskID, cycleID string
		err = tx.QueryRow(ctx, `
			INSERT INTO tasks (title, description, type, status, priority, created_by)
			VALUES ($1, $2, 'regular', 'planned', 'normal', $3)
			RETURNING id::text
		`, s.Title, s.Description, s.CreatedBy).Scan(&taskID)
		if err != nil { return created, fmt.Errorf("create recurring task: %w", err) }

		err = tx.QueryRow(ctx, `
			INSERT INTO task_cycles (task_id, cycle_number, planned_start_date, planned_due_date)
			VALUES ($1, 1, $2, $3) RETURNING id::text
		`, taskID, periodStart, s.NextDueDate).Scan(&cycleID)
		if err != nil { return created, fmt.Errorf("create recurring task cycle: %w", err) }

		if _, err := tx.Exec(ctx, `
			INSERT INTO task_status_history (task_id, cycle_id, previous_status, new_status, changed_by)
			VALUES ($1, $2, NULL, 'planned', $3)
		`, taskID, cycleID, s.CreatedBy); err != nil {
			return created, fmt.Errorf("write recurring initial status: %w", err)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO task_assignees (task_id, user_id, assigned_by)
			SELECT $1, members.user_id, $2 FROM (
				SELECT $3::uuid AS user_id
				UNION SELECT user_id FROM regular_series_assignees WHERE series_id = $4
			) members
			JOIN users u ON u.id = members.user_id AND u.is_active = TRUE
			ON CONFLICT (task_id, user_id) DO NOTHING
		`, taskID, s.CreatedBy, s.ResponsibleID, s.ID)
		if err != nil { return created, fmt.Errorf("assign recurring task users: %w", err) }

		if err := writeTaskEvent(ctx, tx, taskID, &cycleID, s.CreatedBy,
			"regular_occurrence_created", nil, map[string]any{"series_id": s.ID, "period_number": periodNumber}, ""); err != nil {
			return created, err
		}
		snapshot, err := json.Marshal(map[string]any{
			"id": taskID, "title": s.Title, "description": s.Description,
			"type": "regular", "status": "planned", "priority": "normal",
			"created_by": s.CreatedBy, "cycle_number": 1,
			"planned_start_date": periodStart.Format("2006-01-02"),
			"planned_due_date": s.NextDueDate.Format("2006-01-02"),
		})
		if err != nil { return created, fmt.Errorf("marshal recurring task snapshot: %w", err) }
		if _, err := tx.Exec(ctx, `
			INSERT INTO task_versions (task_id, version_number, snapshot, changed_by)
			VALUES ($1, 1, $2::jsonb, $3)
		`, taskID, snapshot, s.CreatedBy); err != nil {
			return created, fmt.Errorf("save recurring task version: %w", err)
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO regular_occurrences
				(series_id, task_id, previous_occurrence_id, period_number, period_start, period_due)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, s.ID, taskID, previousOccurrenceID, periodNumber, periodStart, s.NextDueDate); err != nil {
			return created, fmt.Errorf("save recurring occurrence: %w", err)
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO notifications (user_id, task_id, type, title, message)
			SELECT a.user_id, $1, 'regular_task_ready', 'Повторяющаяся задача готова к работе', $2
			FROM task_assignees a WHERE a.task_id = $1
		`, taskID, s.Title); err != nil {
			return created, fmt.Errorf("notify recurring assignees: %w", err)
		}
		if err := writeSeriesEvent(ctx, tx, s.ID, s.CreatedBy, "occurrence_created", nil,
			map[string]any{"task_id": taskID, "period_number": periodNumber}); err != nil {
			return created, err
		}
		created++
	}

	if err := tx.Commit(ctx); err != nil { return created, fmt.Errorf("commit due recurring tasks: %w", err) }
	return created, nil
}

func writeSeriesEvent(ctx context.Context, tx pgx.Tx, id, actor, event string, oldValue, newValue any) error {
	var oldJSON, newJSON any
	if oldValue != nil {
		value, err := json.Marshal(oldValue)
		if err != nil { return fmt.Errorf("marshal previous series value: %w", err) }
		oldJSON = value
	}
	if newValue != nil {
		value, err := json.Marshal(newValue)
		if err != nil { return fmt.Errorf("marshal new series value: %w", err) }
		newJSON = value
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO regular_series_events (series_id, actor_id, event_type, old_value, new_value)
		VALUES ($1, $2, $3, $4::jsonb, $5::jsonb)
	`, id, actor, event, oldJSON, newJSON)
	if err != nil { return fmt.Errorf("write recurring series event: %w", err) }
	return nil
}

func saveSeriesVersion(ctx context.Context, tx pgx.Tx, s *recapp.Series, actor string) error {
	snapshot, err := json.Marshal(s)
	if err != nil { return fmt.Errorf("marshal recurring series snapshot: %w", err) }
	var version int
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(version_number), 0) + 1
		FROM regular_series_versions WHERE series_id = $1
	`, s.ID).Scan(&version)
	if err != nil { return fmt.Errorf("get recurring series version: %w", err) }
	if _, err := tx.Exec(ctx, `
		INSERT INTO regular_series_versions (series_id, version_number, snapshot, changed_by)
		VALUES ($1, $2, $3::jsonb, $4)
	`, s.ID, version, snapshot, actor); err != nil {
		return fmt.Errorf("save recurring series version: %w", err)
	}
	return nil
}



// Update changes the series definition atomically and preserves an immutable version/event record.
func (r *RecurrenceRepository) Update(ctx context.Context, actor string, admin bool, id string, in recapp.CreateInput) (*recapp.Series, error) {
 tx, err := r.pool.Begin(ctx)
 if err != nil { return nil, fmt.Errorf("begin recurring series update: %w", err) }
 defer tx.Rollback(ctx)

 s, err := scanSeries(tx.QueryRow(ctx, seriesSelect+`
  WHERE s.id = $1 AND ($3::boolean OR s.created_by = $2 OR s.responsible_id = $2)
  FOR UPDATE OF s
 `, id, actor, admin))
 if errors.Is(err, pgx.ErrNoRows) { return nil, recapp.ErrNotFound }
 if err != nil { return nil, fmt.Errorf("lock recurring series for update: %w", err) }
 if s.Status == "stopped" { return nil, recapp.ErrInvalidInput }

 old := *s
 _, err = tx.Exec(ctx, `
  UPDATE regular_series SET title=$2, description=$3, responsible_id=$4,
   interval_value=$5, interval_unit=$6, next_due_date=$7,
   reminder_days_before=$8, updated_at=NOW()
  WHERE id=$1
 `, id, in.Title, in.Description, in.ResponsibleID, in.IntervalValue,
  in.IntervalUnit, in.NextDueDate, in.ReminderDaysBefore)
 if err != nil { return nil, fmt.Errorf("update recurring series fields: %w", err) }

 ids := uniqueIDs(append([]string{in.ResponsibleID}, in.AssigneeIDs...))
 var activeCount int
 if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE id=ANY($1::uuid[]) AND is_active=TRUE`, ids).Scan(&activeCount); err != nil {
  return nil, fmt.Errorf("validate recurring series assignees: %w", err)
 }
 if activeCount != len(ids) { return nil, recapp.ErrInvalidInput }
 if _, err := tx.Exec(ctx, `DELETE FROM regular_series_assignees WHERE series_id=$1`, id); err != nil {
  return nil, fmt.Errorf("replace recurring series assignees: %w", err)
 }
 if _, err := tx.Exec(ctx, `
  INSERT INTO regular_series_assignees(series_id,user_id)
  SELECT $1,u.id FROM users u WHERE u.id=ANY($2::uuid[]) AND u.is_active=TRUE
 `, id, ids); err != nil { return nil, fmt.Errorf("save recurring series assignees: %w", err) }

 s.Title=in.Title; s.Description=in.Description; s.ResponsibleID=in.ResponsibleID
 s.IntervalValue=in.IntervalValue; s.IntervalUnit=in.IntervalUnit; s.NextDueDate=in.NextDueDate
 s.ReminderDaysBefore=in.ReminderDaysBefore; s.AssigneeIDs=ids
 if err := writeSeriesEvent(ctx, tx, id, actor, "series_updated", &old, s); err != nil { return nil, err }
 if err := saveSeriesVersion(ctx, tx, s, actor); err != nil { return nil, err }
 if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit recurring series update: %w", err) }
 return s, nil
}

func (r *RecurrenceRepository) ListComments(ctx context.Context, actor string, admin bool, seriesID string, limit int) ([]recapp.Comment, error) {
 rows, err := r.pool.Query(ctx, `
  SELECT c.id::text,c.series_id::text,c.author_id::text,c.content,c.created_at,c.updated_at
  FROM regular_series_comments c JOIN regular_series s ON s.id=c.series_id
  WHERE c.series_id=$1 AND ($3::boolean OR s.created_by=$2 OR s.responsible_id=$2 OR
   EXISTS(SELECT 1 FROM regular_series_assignees a WHERE a.series_id=s.id AND a.user_id=$2))
  ORDER BY c.created_at DESC,c.id DESC LIMIT $4
 `, seriesID, actor, admin, limit)
 if err != nil { return nil, fmt.Errorf("list recurring series comments: %w", err) }
 defer rows.Close()
 items:=make([]recapp.Comment,0)
 for rows.Next(){var c recapp.Comment;if err:=rows.Scan(&c.ID,&c.SeriesID,&c.AuthorID,&c.Content,&c.CreatedAt,&c.UpdatedAt);err!=nil{return nil,fmt.Errorf("scan recurring series comment: %w",err)};items=append(items,c)}
 if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate recurring series comments: %w",err)}
 var allowed bool
 if err:=r.pool.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM regular_series s WHERE s.id=$1 AND ($3::boolean OR s.created_by=$2 OR s.responsible_id=$2 OR EXISTS(SELECT 1 FROM regular_series_assignees a WHERE a.series_id=s.id AND a.user_id=$2)))`,seriesID,actor,admin).Scan(&allowed);err!=nil{return nil,fmt.Errorf("check recurring series access: %w",err)}
 if !allowed{return nil,recapp.ErrNotFound}
 return items,nil
}

func (r *RecurrenceRepository) AddComment(ctx context.Context, actor string, admin bool, seriesID, content string) (*recapp.Comment,error) {
 var c recapp.Comment
 err:=r.pool.QueryRow(ctx,`
  INSERT INTO regular_series_comments(series_id,author_id,content)
  SELECT s.id,$2,$3 FROM regular_series s
  WHERE s.id=$1 AND ($4::boolean OR s.created_by=$2 OR s.responsible_id=$2 OR
   EXISTS(SELECT 1 FROM regular_series_assignees a WHERE a.series_id=s.id AND a.user_id=$2))
  RETURNING id::text,series_id::text,author_id::text,content,created_at,updated_at
 `,seriesID,actor,content,admin).Scan(&c.ID,&c.SeriesID,&c.AuthorID,&c.Content,&c.CreatedAt,&c.UpdatedAt)
 if errors.Is(err,pgx.ErrNoRows){return nil,recapp.ErrNotFound}
 if err!=nil{return nil,fmt.Errorf("add recurring series comment: %w",err)}
 return &c,nil
}

var _ recapp.Repository = (*RecurrenceRepository)(nil)
