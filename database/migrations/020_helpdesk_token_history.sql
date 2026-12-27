-- Сохранить историю ссылок Helpdesk, чтобы ротация не отключала старые приглашения.
BEGIN;
CREATE TABLE IF NOT EXISTS helpdesk_submitter_token_history (
    submitter_id UUID NOT NULL REFERENCES helpdesk_submitters(id) ON DELETE CASCADE,
    token_hash CHAR(64) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (submitter_id,token_hash)
);
GRANT SELECT,INSERT ON helpdesk_submitter_token_history TO defitracker_app;
COMMIT;
