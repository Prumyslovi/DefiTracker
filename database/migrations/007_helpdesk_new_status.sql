BEGIN;
ALTER TABLE helpdesk_requests DROP CONSTRAINT IF EXISTS helpdesk_requests_status_check;
UPDATE helpdesk_requests SET status='new' WHERE status='unclarified';
ALTER TABLE helpdesk_requests ALTER COLUMN status SET DEFAULT 'new';
ALTER TABLE helpdesk_requests ADD CONSTRAINT helpdesk_requests_status_check
 CHECK (status IN ('new','under_review','accepted','rejected','deferred','completed'));
COMMIT;
