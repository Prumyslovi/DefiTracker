-- Выполнять отдельно, не внутри транзакции, от имени владельца БД или администратора.
-- CREATE INDEX CONCURRENTLY не блокирует обычные INSERT/UPDATE/DELETE на всё время построения.

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tasks_created_cursor
    ON tasks (created_at DESC, id DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tasks_creator_cursor
    ON tasks (created_by, created_at DESC, id DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_task_assignees_user_task
    ON task_assignees (user_id, task_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_task_events_task_cursor
    ON task_events (task_id, created_at DESC, id DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_task_comments_latest
    ON task_comments (task_id, created_at DESC, id DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_notifications_user_feed
    ON notifications (user_id, created_at DESC, id DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_task_cycles_current_deadline
    ON task_cycles (planned_due_date, task_id)
    WHERE is_current = TRUE AND planned_due_date IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_regular_occurrences_pending
    ON regular_occurrences (series_id)
    WHERE continuation = 'pending';
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_task_status_history_successful
    ON task_status_history (created_at, task_id)
    WHERE new_status = 'successful';


CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_task_versions_version
    ON task_versions (task_id, version_number DESC);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_regular_series_active_due
    ON regular_series (next_due_date, id)
    WHERE status = 'active';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_regular_series_versions_number
    ON regular_series_versions (series_id, version_number DESC);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_notifications_deadline_dedupe
    ON notifications (user_id, task_id, type, message)
    WHERE type IN ('deadline_approaching', 'deadline_overdue');
