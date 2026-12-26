-- Хранить один редактируемый отчёт на каждый месяц без истории версий.
BEGIN;
CREATE TABLE IF NOT EXISTS director_reports (
    report_month DATE PRIMARY KEY,
    content TEXT NOT NULL DEFAULT '',
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    updated_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (EXTRACT(DAY FROM report_month)=1)
);
GRANT SELECT, INSERT, UPDATE ON director_reports TO defitracker_app;
COMMIT;
