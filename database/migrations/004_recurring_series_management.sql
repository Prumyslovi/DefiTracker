BEGIN;

ALTER TABLE regular_series
    ADD COLUMN reminder_days_before SMALLINT NOT NULL DEFAULT 1
    CHECK (reminder_days_before BETWEEN 0 AND 30);

CREATE TABLE regular_series_comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    series_id UUID NOT NULL REFERENCES regular_series(id) ON DELETE RESTRICT,
    author_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    content TEXT NOT NULL CHECK (char_length(content) BETWEEN 1 AND 10000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_regular_series_comments_series
    ON regular_series_comments(series_id, created_at DESC, id DESC);

GRANT SELECT, INSERT, UPDATE ON regular_series_comments TO defitracker_app;
REVOKE DELETE ON regular_series_comments FROM defitracker_app;

COMMIT;
