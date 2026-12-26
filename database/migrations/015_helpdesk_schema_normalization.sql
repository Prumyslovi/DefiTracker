-- Исправить категории влияния и статус новой заявки для ранее созданных баз.
BEGIN;
ALTER TABLE helpdesk_requests DROP CONSTRAINT IF EXISTS helpdesk_requests_impact_check;
UPDATE helpdesk_requests
SET impact = CASE impact
    WHEN 'critical_error' THEN 'work_blocked'
    WHEN 'compliance' THEN 'regulatory'
    WHEN 'convenience' THEN 'work_convenience'
    WHEN 'wishlist' THEN 'time_optimization'
    ELSE impact
END;
ALTER TABLE helpdesk_requests
    ADD CONSTRAINT helpdesk_requests_impact_check
    CHECK (impact IN ('financial_risk','work_blocked','regulatory','time_optimization','work_convenience'));

ALTER TABLE helpdesk_requests DROP CONSTRAINT IF EXISTS helpdesk_requests_status_check;
UPDATE helpdesk_requests
SET status='new',updated_at=NOW()
WHERE status IN ('unclarified','submitted','created');
ALTER TABLE helpdesk_requests ALTER COLUMN status SET DEFAULT 'new';
ALTER TABLE helpdesk_requests
    ADD CONSTRAINT helpdesk_requests_status_check
    CHECK (status IN ('new','under_review','accepted','rejected','deferred','completed'));
COMMIT;
