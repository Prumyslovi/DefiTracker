-- Разрешаем связывать одну задачу с несколькими заявками Helpdesk.
-- Составной первичный ключ продолжает запрещать повтор одной и той же пары.
BEGIN;

ALTER TABLE helpdesk_request_tasks
    DROP CONSTRAINT IF EXISTS helpdesk_request_tasks_task_id_key;

CREATE INDEX IF NOT EXISTS idx_helpdesk_request_tasks_task
    ON helpdesk_request_tasks(task_id);

COMMIT;
