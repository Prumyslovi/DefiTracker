BEGIN;

-- Idempotent upgrade: supports both an older persistent Docker volume and
-- a fresh database whose init schema already contains these objects.
CREATE TABLE IF NOT EXISTS notes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    title VARCHAR(160) NOT NULL DEFAULT 'Новая заметка',
    content TEXT NOT NULL DEFAULT '',
    color VARCHAR(24) NOT NULL DEFAULT 'yellow'
        CHECK (color IN ('yellow','blue','green','pink','purple','gray')),
    is_pinned BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (char_length(title) BETWEEN 1 AND 160)
);
CREATE INDEX IF NOT EXISTS idx_notes_owner_pinned_updated
    ON notes(owner_id, is_pinned DESC, updated_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS note_attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    note_id UUID NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    storage_key TEXT NOT NULL UNIQUE,
    original_name VARCHAR(255) NOT NULL,
    media_type VARCHAR(127) NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    sha256 CHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_note_attachments_note
    ON note_attachments(note_id, created_at, id);

CREATE TABLE IF NOT EXISTS helpdesk_submitters (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    department VARCHAR(120) NOT NULL,
    access_token_hash CHAR(64) NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (char_length(trim(first_name)) > 0),
    CHECK (char_length(trim(last_name)) > 0),
    CHECK (char_length(trim(department)) > 0)
);
CREATE INDEX IF NOT EXISTS idx_helpdesk_submitters_active_name
    ON helpdesk_submitters(is_active, last_name, first_name);

CREATE TABLE IF NOT EXISTS helpdesk_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submitter_id UUID NOT NULL REFERENCES helpdesk_submitters(id) ON DELETE RESTRICT,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    impact VARCHAR(32) NOT NULL
        CHECK (impact IN ('convenience','critical_error','wishlist')),
    comment TEXT NOT NULL DEFAULT '',
    status VARCHAR(24) NOT NULL DEFAULT 'unclarified'
        CHECK (status IN ('unclarified','under_review','accepted','rejected','deferred','completed')),
    rejection_reason TEXT,
    deferred_until TIMESTAMPTZ,
    next_reminder_at TIMESTAMPTZ,
    reviewed_by UUID REFERENCES users(id) ON DELETE RESTRICT,
    accepted_by UUID REFERENCES users(id) ON DELETE RESTRICT,
    completed_at TIMESTAMPTZ,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (status <> 'rejected' OR NULLIF(trim(rejection_reason), '') IS NOT NULL),
    CHECK (status <> 'deferred' OR (deferred_until IS NOT NULL AND next_reminder_at IS NOT NULL))
);
-- Align installations created with an earlier draft of this migration.
ALTER TABLE helpdesk_requests DROP CONSTRAINT IF EXISTS helpdesk_requests_impact_check;
ALTER TABLE helpdesk_requests ADD CONSTRAINT helpdesk_requests_impact_check
    CHECK (impact IN ('convenience','critical_error','wishlist'));
CREATE INDEX IF NOT EXISTS idx_helpdesk_requests_status_date
    ON helpdesk_requests(status, submitted_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_helpdesk_requests_due_reminders
    ON helpdesk_requests(next_reminder_at, id)
    WHERE status = 'deferred';

CREATE TABLE IF NOT EXISTS helpdesk_request_attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id UUID NOT NULL REFERENCES helpdesk_requests(id) ON DELETE RESTRICT,
    storage_key TEXT NOT NULL UNIQUE,
    original_name VARCHAR(255) NOT NULL,
    media_type VARCHAR(127) NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    sha256 CHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_helpdesk_request_attachments
    ON helpdesk_request_attachments(request_id, created_at, id);

CREATE TABLE IF NOT EXISTS helpdesk_request_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id UUID NOT NULL REFERENCES helpdesk_requests(id) ON DELETE RESTRICT,
    actor_id UUID REFERENCES users(id) ON DELETE RESTRICT,
    event_type VARCHAR(64) NOT NULL,
    old_value JSONB,
    new_value JSONB,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_helpdesk_request_events
    ON helpdesk_request_events(request_id, created_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS helpdesk_request_tasks (
    request_id UUID NOT NULL REFERENCES helpdesk_requests(id) ON DELETE RESTRICT,
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE RESTRICT,
    linked_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    linked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (request_id, task_id),
    UNIQUE (task_id)
);
CREATE INDEX IF NOT EXISTS idx_helpdesk_request_tasks_task
    ON helpdesk_request_tasks(task_id);

CREATE TABLE IF NOT EXISTS helpdesk_submitter_notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submitter_id UUID NOT NULL REFERENCES helpdesk_submitters(id) ON DELETE RESTRICT,
    request_id UUID NOT NULL REFERENCES helpdesk_requests(id) ON DELETE RESTRICT,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    read_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_helpdesk_submitter_notifications
    ON helpdesk_submitter_notifications(submitter_id, created_at DESC, id DESC);

ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'helpdesk_submitted';
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'helpdesk_reviewed';
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'helpdesk_rejected';
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'helpdesk_deferred';
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'helpdesk_reminder';
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'helpdesk_completed';

GRANT SELECT, INSERT, UPDATE ON notes, note_attachments,
    helpdesk_submitters, helpdesk_requests, helpdesk_request_attachments,
    helpdesk_request_events, helpdesk_request_tasks,
    helpdesk_submitter_notifications TO defitracker_app;
GRANT DELETE ON notes, note_attachments TO defitracker_app;
REVOKE UPDATE, DELETE ON helpdesk_request_events FROM defitracker_app;
REVOKE DELETE ON helpdesk_submitters, helpdesk_requests,
    helpdesk_request_attachments, helpdesk_request_tasks,
    helpdesk_submitter_notifications FROM defitracker_app;

COMMIT;
