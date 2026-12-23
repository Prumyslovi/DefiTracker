BEGIN;
ALTER TABLE helpdesk_requests DROP CONSTRAINT IF EXISTS helpdesk_requests_impact_check;
UPDATE helpdesk_requests
SET impact = CASE impact
    WHEN 'critical_error' THEN 'work_blocked'
    WHEN 'convenience' THEN 'work_convenience'
    WHEN 'wishlist' THEN 'time_optimization'
    ELSE impact
END;
ALTER TABLE helpdesk_requests
    ADD CONSTRAINT helpdesk_requests_impact_check
    CHECK (impact IN ('financial_risk','work_blocked','regulatory','time_optimization','work_convenience'));
COMMIT;
