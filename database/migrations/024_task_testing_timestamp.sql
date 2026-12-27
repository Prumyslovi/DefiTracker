-- Сохранять момент фактической передачи задачи на тестирование для месячного отчёта.
BEGIN;
ALTER TABLE task_cycles ADD COLUMN IF NOT EXISTS testing_at TIMESTAMPTZ;
UPDATE task_cycles c
SET testing_at = (
    SELECT MAX(h.created_at)
    FROM task_status_history h
    WHERE h.cycle_id = c.id AND h.new_status = 'testing'
)
WHERE c.testing_at IS NULL
  AND EXISTS (SELECT 1 FROM task_status_history h WHERE h.cycle_id = c.id AND h.new_status = 'testing');
COMMIT;
