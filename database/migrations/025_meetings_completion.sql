-- Завершённое состояние встреч фиксируется в базе после окончания времени встречи.
BEGIN;
ALTER TABLE meetings DROP CONSTRAINT IF EXISTS meetings_status_check;
ALTER TABLE meetings ADD CONSTRAINT meetings_status_check
    CHECK (status IN ('scheduled','cancelled','completed'));

UPDATE meetings
SET status='completed', updated_at=NOW()
WHERE status='scheduled' AND ends_at<=NOW();
COMMIT;
