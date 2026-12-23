-- Fresh-install counterpart of migration 009.
ALTER TABLE notifications
    ADD COLUMN IF NOT EXISTS request_id UUID
    REFERENCES helpdesk_requests(id) ON DELETE RESTRICT;
CREATE INDEX IF NOT EXISTS idx_notifications_request
    ON notifications(request_id)
    WHERE request_id IS NOT NULL;
