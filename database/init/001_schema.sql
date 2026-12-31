BEGIN;
CREATE EXTENSION IF NOT EXISTS pgcrypto;

\getenv app_password APP_DB_PASSWORD

CREATE ROLE defitracker_app
    LOGIN
    PASSWORD :'app_password';

GRANT CONNECT ON DATABASE defitracker TO defitracker_app;
GRANT USAGE ON SCHEMA public TO defitracker_app;

-- Enumerations
CREATE TYPE user_role AS ENUM ('admin', 'user');

CREATE TYPE task_type AS ENUM ('standard', 'regular');

CREATE TYPE task_status AS ENUM (
    'planned',
    'in_progress',
    'reassessment',
    'testing',
    'successful',
    'not_relevant'
);

CREATE TYPE task_priority AS ENUM (
    'undefined',
    'low',
    'normal',
    'high',
    'critical'
);

CREATE TYPE regular_series_status AS ENUM (
    'active',
    'paused',
    'stopped'
);

CREATE TYPE continuation_decision AS ENUM (
    'pending',
    'continued',
    'skipped'
);

CREATE TYPE notification_type AS ENUM (
    'deadline_approaching',
    'deadline_overdue',
    'task_assigned',
    'task_status_changed',
    'regular_task_ready',
    'regular_continuation',
    'meeting_invitation',
    'meeting_response',
    'meeting_reschedule'
);

-- Users
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,

    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    avatar_path TEXT,
    availability VARCHAR(16) NOT NULL DEFAULT 'available' CHECK (availability IN ('available','busy','away')),

    role user_role NOT NULL DEFAULT 'user',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_name
    ON users(last_name, first_name);

-- Authentication sessions
CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,

    refresh_token_hash TEXT NOT NULL UNIQUE,
    token_family_id UUID NOT NULL DEFAULT gen_random_uuid(),

    device_name VARCHAR(255),
    ip_address INET,

    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    last_used_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_user_sessions_user
    ON user_sessions(user_id);

CREATE INDEX idx_user_sessions_family
    ON user_sessions(token_family_id);

-- Authentication audit
CREATE TABLE auth_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID REFERENCES users(id) ON DELETE RESTRICT,
    email VARCHAR(255),
    ip_address INET,

    event_type VARCHAR(50) NOT NULL,
    success BOOLEAN NOT NULL,
    details JSONB NOT NULL DEFAULT '{}'::JSONB,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_auth_events_user
    ON auth_events(user_id, created_at DESC);

-- User preferences
CREATE TABLE user_preferences (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE RESTRICT,

    theme VARCHAR(10) NOT NULL DEFAULT 'system'
        CHECK (theme IN ('light', 'dark', 'system')),

    settings JSONB NOT NULL DEFAULT '{}'::JSONB,
    saved_filters JSONB NOT NULL DEFAULT '{}'::JSONB,

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Tasks
CREATE TABLE tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',

    type task_type NOT NULL DEFAULT 'standard',
    status task_status NOT NULL DEFAULT 'planned',
    priority task_priority NOT NULL DEFAULT 'normal',

    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,

    archived_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tasks_status
    ON tasks(status);

CREATE INDEX idx_tasks_type
    ON tasks(type);

CREATE INDEX idx_tasks_priority
    ON tasks(priority);

CREATE INDEX idx_tasks_created_by
    ON tasks(created_by);

CREATE INDEX idx_tasks_created_at
    ON tasks(created_at DESC);

CREATE INDEX idx_tasks_search
    ON tasks USING GIN (
        to_tsvector('russian', title || ' ' || description)
    );

-- Task assignees
CREATE TABLE task_assignees (
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,

    assigned_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (task_id, user_id)
);

CREATE INDEX idx_task_assignees_user
    ON task_assignees(user_id);

-- Task execution cycles
CREATE TABLE task_cycles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE RESTRICT,

    cycle_number INTEGER NOT NULL CHECK (cycle_number > 0),

    planned_start_date DATE,
    planned_due_date DATE,

    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    testing_at TIMESTAMPTZ,

    rework_reason TEXT,

    is_current BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (task_id, cycle_number),

    CHECK (
        planned_due_date IS NULL
        OR planned_start_date IS NULL
        OR planned_due_date >= planned_start_date
    ),

    CHECK (
        cycle_number = 1
        OR NULLIF(TRIM(rework_reason), '') IS NOT NULL
    )
);

CREATE UNIQUE INDEX idx_task_cycles_current
    ON task_cycles(task_id)
    WHERE is_current = TRUE;

CREATE INDEX idx_task_cycles_due_date
    ON task_cycles(planned_due_date);

-- Complete task versions
CREATE TABLE task_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE RESTRICT,
    version_number INTEGER NOT NULL,

    snapshot JSONB NOT NULL,

    changed_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (task_id, version_number)
);

CREATE INDEX idx_task_versions_task
    ON task_versions(task_id, changed_at DESC);

CREATE INDEX idx_task_versions_version
    ON task_versions(task_id, version_number DESC);

-- Task event history
CREATE TABLE task_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE RESTRICT,
    cycle_id UUID REFERENCES task_cycles(id) ON DELETE RESTRICT,

    actor_id UUID REFERENCES users(id) ON DELETE RESTRICT,

    event_type VARCHAR(80) NOT NULL,
    old_value JSONB,
    new_value JSONB,
    reason TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_task_events_task
    ON task_events(task_id, created_at DESC);

CREATE INDEX idx_task_events_actor
    ON task_events(actor_id, created_at DESC);

-- Status transitions
CREATE TABLE task_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE RESTRICT,
    cycle_id UUID REFERENCES task_cycles(id) ON DELETE RESTRICT,

    previous_status task_status,
    new_status task_status NOT NULL,

    changed_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    reason TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (
        new_status <> 'not_relevant'
        OR NULLIF(TRIM(reason), '') IS NOT NULL
    )
);

CREATE INDEX idx_task_status_history_task
    ON task_status_history(task_id, created_at DESC);

-- Task comments and notes
CREATE TABLE task_comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE RESTRICT,
    author_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,

    content TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_task_comments_task
    ON task_comments(task_id, created_at);

-- Comment edit history
CREATE TABLE task_comment_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    comment_id UUID NOT NULL REFERENCES task_comments(id) ON DELETE RESTRICT,
    previous_content TEXT NOT NULL,

    changed_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_comment_versions_comment
    ON task_comment_versions(comment_id, changed_at DESC);

-- Regular task templates / series
CREATE TABLE regular_series (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',

    responsible_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,

    interval_value INTEGER NOT NULL CHECK (interval_value > 0),
    interval_unit VARCHAR(20) NOT NULL
        CHECK (interval_unit IN ('day', 'week', 'month', 'year')),

    next_due_date DATE NOT NULL,
    reminder_days_before SMALLINT NOT NULL DEFAULT 1 CHECK (reminder_days_before BETWEEN 0 AND 30),

    status regular_series_status NOT NULL DEFAULT 'active',

    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_regular_series_responsible
    ON regular_series(responsible_id);

CREATE INDEX idx_regular_series_status
    ON regular_series(status);

CREATE INDEX idx_regular_series_due_date
    ON regular_series(next_due_date);

CREATE INDEX idx_regular_series_active_due
    ON regular_series(next_due_date, id)
    WHERE status = 'active';

-- Regular series assignees
CREATE TABLE regular_series_assignees (
    series_id UUID NOT NULL REFERENCES regular_series(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,

    PRIMARY KEY (series_id, user_id)
);

-- Comments attached to a recurring series (separate from generated task comments).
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

-- Regular series versions
CREATE TABLE regular_series_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    series_id UUID NOT NULL REFERENCES regular_series(id) ON DELETE RESTRICT,
    version_number INTEGER NOT NULL,

    snapshot JSONB NOT NULL,

    changed_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (series_id, version_number)
);

CREATE INDEX idx_regular_series_versions
    ON regular_series_versions(series_id, changed_at DESC);

CREATE INDEX idx_regular_series_versions_number
    ON regular_series_versions(series_id, version_number DESC);

-- Regular series event history
CREATE TABLE regular_series_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    series_id UUID NOT NULL REFERENCES regular_series(id) ON DELETE RESTRICT,
    actor_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,

    event_type VARCHAR(80) NOT NULL,
    old_value JSONB,
    new_value JSONB,
    reason TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_regular_series_events
    ON regular_series_events(series_id, created_at DESC);

-- Regular task occurrences
CREATE TABLE regular_occurrences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    series_id UUID NOT NULL REFERENCES regular_series(id) ON DELETE RESTRICT,
    task_id UUID NOT NULL UNIQUE REFERENCES tasks(id) ON DELETE RESTRICT,

    previous_occurrence_id UUID
        REFERENCES regular_occurrences(id) ON DELETE RESTRICT,

    period_number INTEGER NOT NULL CHECK (period_number > 0),

    period_start DATE NOT NULL,
    period_due DATE NOT NULL,

    continuation continuation_decision NOT NULL DEFAULT 'pending',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (series_id, period_number),

    CHECK (period_due >= period_start)
);

CREATE INDEX idx_regular_occurrences_series
    ON regular_occurrences(series_id, period_number);

-- Tags
CREATE TABLE tags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name VARCHAR(100) NOT NULL UNIQUE,
    color VARCHAR(20),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE task_tags (
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE RESTRICT,
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE RESTRICT,

    PRIMARY KEY (task_id, tag_id)
);

-- In-app notifications
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    task_id UUID REFERENCES tasks(id) ON DELETE RESTRICT,

    type notification_type NOT NULL,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL DEFAULT '',

    is_read BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    read_at TIMESTAMPTZ
);

CREATE INDEX idx_notifications_user_unread
    ON notifications(user_id, created_at DESC)
    WHERE is_read = FALSE;

CREATE INDEX idx_notifications_user_feed
    ON notifications(user_id, created_at DESC, id DESC);

CREATE INDEX idx_notifications_deadline_dedupe
    ON notifications(user_id, task_id, type, message)
    WHERE type IN ('deadline_approaching', 'deadline_overdue');

-- Application permissions
GRANT SELECT, INSERT, UPDATE
    ON ALL TABLES IN SCHEMA public
    TO defitracker_app;

REVOKE DELETE
    ON ALL TABLES IN SCHEMA public
    FROM defitracker_app;

-- Состав исполнителей — изменяемое состояние, в отличие от истории и версий.
GRANT DELETE ON task_assignees TO defitracker_app;

-- History records are immutable
REVOKE UPDATE
    ON task_versions,
       task_events,
       task_status_history,
       task_comment_versions,
       regular_series_versions,
       regular_series_events,
       auth_events
    FROM defitracker_app;

ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE
    ON TABLES TO defitracker_app;


-- Notes: private, owner-scoped scratchpads.
CREATE TABLE notes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    title VARCHAR(160) NOT NULL DEFAULT 'Новая заметка',
    content TEXT NOT NULL DEFAULT '',
    color VARCHAR(24) NOT NULL DEFAULT 'yellow'
        CHECK (color IN ('yellow','blue','green','pink','purple','gray')),
    is_pinned BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    deleted_by UUID REFERENCES users(id) ON DELETE RESTRICT,
    CHECK (char_length(title) BETWEEN 1 AND 160)
);
CREATE INDEX idx_notes_owner_pinned_updated
    ON notes(owner_id, is_pinned DESC, updated_at DESC, id DESC);
CREATE INDEX idx_notes_deleted_at
    ON notes(deleted_at DESC, id DESC) WHERE deleted_at IS NOT NULL;

CREATE TABLE note_attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    note_id UUID NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    storage_key TEXT NOT NULL UNIQUE,
    original_name VARCHAR(255) NOT NULL,
    media_type VARCHAR(127) NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    sha256 CHAR(64) NOT NULL,
    data BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_note_attachments_note ON note_attachments(note_id, created_at, id);

-- Helpdesk requesters are lightweight employee identities, not application accounts.
-- A hash verifies the per-employee token; an authenticated encryption envelope lets admins recover the current URL without storing plaintext.
CREATE TABLE helpdesk_submitters (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    department VARCHAR(120) NOT NULL,
    access_token_hash CHAR(64) NOT NULL UNIQUE,
    access_token_ciphertext BYTEA,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (char_length(trim(first_name)) > 0),
    CHECK (char_length(trim(last_name)) > 0),
    CHECK (char_length(trim(department)) > 0)
);
CREATE INDEX idx_helpdesk_submitters_active_name
    ON helpdesk_submitters(is_active, last_name, first_name);

CREATE TABLE helpdesk_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submitter_id UUID NOT NULL REFERENCES helpdesk_submitters(id) ON DELETE RESTRICT,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    impact VARCHAR(32) NOT NULL
        CHECK (impact IN ('financial_risk','work_blocked','compliance','time_optimization','convenience')),
    comment TEXT NOT NULL DEFAULT '',
    status VARCHAR(24) NOT NULL DEFAULT 'new'
        CHECK (status IN ('new','under_review','accepted','rejected','deferred','completed')),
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
CREATE INDEX idx_helpdesk_requests_status_date
    ON helpdesk_requests(status, submitted_at DESC, id DESC);
CREATE INDEX idx_helpdesk_requests_due_reminders
    ON helpdesk_requests(next_reminder_at, id)
    WHERE status = 'deferred';

CREATE TABLE helpdesk_request_attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id UUID NOT NULL REFERENCES helpdesk_requests(id) ON DELETE RESTRICT,
    storage_key TEXT NOT NULL UNIQUE,
    original_name VARCHAR(255) NOT NULL,
    media_type VARCHAR(127) NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    sha256 CHAR(64) NOT NULL,
    data BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_helpdesk_request_attachments
    ON helpdesk_request_attachments(request_id, created_at, id);

CREATE TABLE helpdesk_request_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id UUID NOT NULL REFERENCES helpdesk_requests(id) ON DELETE RESTRICT,
    actor_id UUID REFERENCES users(id) ON DELETE RESTRICT,
    event_type VARCHAR(64) NOT NULL,
    old_value JSONB,
    new_value JSONB,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_helpdesk_request_events
    ON helpdesk_request_events(request_id, created_at DESC, id DESC);

CREATE TABLE helpdesk_request_tasks (
    request_id UUID NOT NULL REFERENCES helpdesk_requests(id) ON DELETE RESTRICT,
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE RESTRICT,
    linked_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    linked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (request_id, task_id)
);
CREATE INDEX idx_helpdesk_request_tasks_task ON helpdesk_request_tasks(task_id);

ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'helpdesk_submitted';
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'helpdesk_reviewed';
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'helpdesk_rejected';
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'helpdesk_deferred';
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'helpdesk_reminder';
ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'helpdesk_completed';

GRANT SELECT, INSERT, UPDATE ON notes, note_attachments,
    helpdesk_submitters, helpdesk_requests, helpdesk_request_attachments,
    helpdesk_request_events, helpdesk_request_tasks TO defitracker_app;
GRANT DELETE ON notes, note_attachments TO defitracker_app;
REVOKE UPDATE, DELETE ON helpdesk_request_events FROM defitracker_app;
REVOKE DELETE ON helpdesk_submitters, helpdesk_requests,
    helpdesk_request_attachments, helpdesk_request_tasks FROM defitracker_app;
GRANT DELETE ON helpdesk_request_tasks TO defitracker_app;
GRANT DELETE ON helpdesk_request_attachments TO defitracker_app;

-- Helpdesk requester notifications, attachments and automatic completion.
CREATE TABLE helpdesk_submitter_notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submitter_id UUID NOT NULL REFERENCES helpdesk_submitters(id) ON DELETE RESTRICT,
    request_id UUID NOT NULL REFERENCES helpdesk_requests(id) ON DELETE RESTRICT,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    read_at TIMESTAMPTZ
);
CREATE INDEX idx_helpdesk_submitter_notifications
    ON helpdesk_submitter_notifications(submitter_id, created_at DESC, id DESC);
ALTER TABLE note_attachments ADD COLUMN IF NOT EXISTS data BYTEA;
ALTER TABLE helpdesk_request_attachments ADD COLUMN IF NOT EXISTS data BYTEA;
ALTER TABLE helpdesk_requests DROP CONSTRAINT IF EXISTS helpdesk_requests_impact_check;
ALTER TABLE helpdesk_requests ADD CONSTRAINT helpdesk_requests_impact_check
    CHECK (impact IN ('financial_risk','work_blocked','regulatory','time_optimization','work_convenience'));
GRANT SELECT, INSERT, UPDATE ON helpdesk_submitter_notifications TO defitracker_app;
REVOKE DELETE ON helpdesk_submitter_notifications FROM defitracker_app;

CREATE OR REPLACE FUNCTION complete_helpdesk_request_when_tasks_finish()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE linked_request RECORD;
BEGIN
 IF NEW.status <> 'successful' OR OLD.status = NEW.status THEN RETURN NEW; END IF;
 -- Все успешные связанные задачи завершают заявку, даже если её рассмотрение отложено.
 -- Явный отказ не должен автоматически заменяться статусом «Выполнена».
 FOR linked_request IN
  SELECT q.id,q.submitter_id,q.status FROM helpdesk_request_tasks l
  JOIN helpdesk_requests q ON q.id=l.request_id
  WHERE l.task_id=NEW.id AND q.status IN ('accepted','deferred','under_review')
   AND EXISTS(SELECT 1 FROM helpdesk_request_tasks x WHERE x.request_id=q.id)
   AND NOT EXISTS(SELECT 1 FROM helpdesk_request_tasks x JOIN tasks t ON t.id=x.task_id WHERE x.request_id=q.id AND t.status<>'successful')
  FOR UPDATE OF q
 LOOP
  UPDATE helpdesk_requests SET status='completed',completed_at=NOW(),updated_at=NOW() WHERE id=linked_request.id AND status=linked_request.status;
  IF FOUND THEN
   INSERT INTO helpdesk_request_events(request_id,event_type,old_value,new_value) VALUES(linked_request.id,'completed_automatically',jsonb_build_object('status',linked_request.status),'{"status":"completed"}'::jsonb);
   INSERT INTO helpdesk_submitter_notifications(submitter_id,request_id,title,message) VALUES(linked_request.submitter_id,linked_request.id,'Заявка выполнена','Все задачи, связанные с заявкой, успешно завершены.');
  END IF;
 END LOOP;
 RETURN NEW;
END; $$;
CREATE TRIGGER trg_complete_helpdesk_request AFTER UPDATE OF status ON tasks
FOR EACH ROW EXECUTE FUNCTION complete_helpdesk_request_when_tasks_finish();
COMMIT;
-- Вложения задач хранятся отдельно от описания и доступны участникам задачи.
CREATE TABLE IF NOT EXISTS task_attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE RESTRICT,
    uploaded_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    storage_key TEXT NOT NULL UNIQUE,
    original_name VARCHAR(255) NOT NULL,
    media_type VARCHAR(127) NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    sha256 CHAR(64) NOT NULL,
    data BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_task_attachments_task
    ON task_attachments(task_id, created_at, id);
GRANT SELECT, INSERT, DELETE ON task_attachments TO defitracker_app;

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

-- Встречи, внутренние участники, заявители Helpdesk и внешние гости.
CREATE TABLE IF NOT EXISTS meetings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    purpose TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    outcome TEXT NOT NULL DEFAULT '',
    location_type VARCHAR(16) NOT NULL DEFAULT '' CHECK (location_type IN ('','place','call','video')),
    location_details VARCHAR(1000) NOT NULL DEFAULT '',
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'scheduled'
        CHECK (status IN ('scheduled','cancelled','completed')),
    created_by UUID REFERENCES users(id) ON DELETE RESTRICT,
    created_by_submitter UUID REFERENCES helpdesk_submitters(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (ends_at > starts_at),
    CONSTRAINT meetings_organizer_check CHECK (num_nonnulls(created_by,created_by_submitter)=1)
);
CREATE INDEX IF NOT EXISTS idx_meetings_time ON meetings(starts_at,ends_at) WHERE status='scheduled';
CREATE INDEX IF NOT EXISTS idx_meetings_creator ON meetings(created_by,starts_at DESC);
CREATE INDEX IF NOT EXISTS idx_meetings_submitter_creator ON meetings(created_by_submitter,starts_at DESC);

CREATE TABLE IF NOT EXISTS meeting_internal_participants (
    meeting_id UUID NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    response VARCHAR(24) NOT NULL DEFAULT 'pending'
        CHECK (response IN ('pending','attending','not_attending','time_proposed')),
    attended BOOLEAN,
    proposed_start_at TIMESTAMPTZ,
    proposed_end_at TIMESTAMPTZ,
    response_comment TEXT NOT NULL DEFAULT '',
    responded_at TIMESTAMPTZ,
    PRIMARY KEY (meeting_id,user_id),
    CHECK ((proposed_start_at IS NULL AND proposed_end_at IS NULL) OR
           (proposed_start_at IS NOT NULL AND proposed_end_at > proposed_start_at))
);
CREATE INDEX IF NOT EXISTS idx_meeting_internal_user ON meeting_internal_participants(user_id,meeting_id);

CREATE TABLE IF NOT EXISTS meeting_submitter_participants (
    meeting_id UUID NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
    submitter_id UUID NOT NULL REFERENCES helpdesk_submitters(id) ON DELETE RESTRICT,
    response VARCHAR(24) NOT NULL DEFAULT 'pending'
        CHECK (response IN ('pending','attending','not_attending','time_proposed')),
    attended BOOLEAN,
    proposed_start_at TIMESTAMPTZ,
    proposed_end_at TIMESTAMPTZ,
    response_comment TEXT NOT NULL DEFAULT '',
    responded_at TIMESTAMPTZ,
    PRIMARY KEY (meeting_id,submitter_id),
    CHECK ((proposed_start_at IS NULL AND proposed_end_at IS NULL) OR
           (proposed_start_at IS NOT NULL AND proposed_end_at > proposed_start_at))
);
CREATE INDEX IF NOT EXISTS idx_meeting_submitter ON meeting_submitter_participants(submitter_id,meeting_id);

CREATE TABLE IF NOT EXISTS meeting_external_participants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    meeting_id UUID NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
    company VARCHAR(255) NOT NULL DEFAULT '',
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    contact VARCHAR(500) NOT NULL DEFAULT '',
    attended BOOLEAN,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_meeting_external_meeting ON meeting_external_participants(meeting_id,created_at);

ALTER TABLE notifications ADD COLUMN IF NOT EXISTS meeting_id UUID REFERENCES meetings(id) ON DELETE RESTRICT;
CREATE INDEX IF NOT EXISTS idx_notifications_meeting ON notifications(meeting_id) WHERE meeting_id IS NOT NULL;
ALTER TABLE helpdesk_submitter_notifications ALTER COLUMN request_id DROP NOT NULL;
ALTER TABLE helpdesk_submitter_notifications ADD COLUMN IF NOT EXISTS meeting_id UUID REFERENCES meetings(id) ON DELETE RESTRICT;
ALTER TABLE helpdesk_submitter_notifications DROP CONSTRAINT IF EXISTS helpdesk_submitter_notifications_target_check;
ALTER TABLE helpdesk_submitter_notifications ADD CONSTRAINT helpdesk_submitter_notifications_target_check
    CHECK (request_id IS NOT NULL OR meeting_id IS NOT NULL);
CREATE INDEX IF NOT EXISTS idx_helpdesk_submitter_meeting_notifications
    ON helpdesk_submitter_notifications(meeting_id,created_at DESC) WHERE meeting_id IS NOT NULL;

GRANT SELECT,INSERT,UPDATE ON meetings TO defitracker_app;
GRANT SELECT,INSERT,UPDATE,DELETE ON meeting_internal_participants TO defitracker_app;
GRANT SELECT,INSERT,UPDATE,DELETE ON meeting_submitter_participants TO defitracker_app;
GRANT SELECT,INSERT,UPDATE,DELETE ON meeting_external_participants TO defitracker_app;

-- Сохранять предыдущие хеши ссылок заявителей, чтобы старые ссылки продолжали работать.
CREATE TABLE IF NOT EXISTS helpdesk_submitter_token_history (
    submitter_id UUID NOT NULL REFERENCES helpdesk_submitters(id) ON DELETE CASCADE,
    token_hash CHAR(64) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (submitter_id,token_hash)
);
GRANT SELECT,INSERT,DELETE ON helpdesk_submitter_token_history TO defitracker_app;
