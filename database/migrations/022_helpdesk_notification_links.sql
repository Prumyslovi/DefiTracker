-- Добавить связь уведомлений с заявками Helpdesk.
-- Существующие уведомления сохраняются: поле остаётся пустым для уведомлений,
-- которые относятся к задачам, а новые уведомления заявок получают внешний ключ.
BEGIN;

ALTER TABLE notifications
    ADD COLUMN IF NOT EXISTS request_id UUID
    REFERENCES helpdesk_requests(id) ON DELETE RESTRICT;

CREATE INDEX IF NOT EXISTS idx_notifications_request
    ON notifications(request_id)
    WHERE request_id IS NOT NULL;

COMMIT;
