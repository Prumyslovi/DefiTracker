-- Нормализация статусов Helpdesk для баз, созданных до перехода на статус «Новая».
-- Миграция идемпотентна: её можно безопасно повторить.
BEGIN;

ALTER TABLE helpdesk_requests
    DROP CONSTRAINT IF EXISTS helpdesk_requests_status_check;

UPDATE helpdesk_requests
SET status = 'new',
    updated_at = NOW()
WHERE status IN ('unclarified', 'submitted', 'created');

ALTER TABLE helpdesk_requests
    ALTER COLUMN status SET DEFAULT 'new';

ALTER TABLE helpdesk_requests
    ADD CONSTRAINT helpdesk_requests_status_check
    CHECK (status IN ('new', 'under_review', 'accepted', 'rejected', 'deferred', 'completed'));

CREATE INDEX IF NOT EXISTS idx_helpdesk_requests_status_submitted
    ON helpdesk_requests (status, submitted_at DESC);

COMMIT;
