-- Добавить встречи, приглашения и ответы участников.
BEGIN;
DO $$ BEGIN
    ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'meeting_invitation';
    ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'meeting_response';
    ALTER TYPE notification_type ADD VALUE IF NOT EXISTS 'meeting_reschedule';
END $$;
CREATE TABLE IF NOT EXISTS meetings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    purpose TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled','cancelled')),
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (ends_at > starts_at)
);
CREATE INDEX IF NOT EXISTS idx_meetings_time ON meetings(starts_at,ends_at) WHERE status='scheduled';
CREATE INDEX IF NOT EXISTS idx_meetings_creator ON meetings(created_by,starts_at DESC);
CREATE TABLE IF NOT EXISTS meeting_internal_participants (
    meeting_id UUID NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    response VARCHAR(24) NOT NULL DEFAULT 'pending' CHECK (response IN ('pending','attending','not_attending','time_proposed')),
    proposed_start_at TIMESTAMPTZ,
    proposed_end_at TIMESTAMPTZ,
    response_comment TEXT NOT NULL DEFAULT '',
    responded_at TIMESTAMPTZ,
    PRIMARY KEY (meeting_id,user_id),
    CHECK ((proposed_start_at IS NULL AND proposed_end_at IS NULL) OR (proposed_start_at IS NOT NULL AND proposed_end_at > proposed_start_at))
);
CREATE INDEX IF NOT EXISTS idx_meeting_internal_user ON meeting_internal_participants(user_id,meeting_id);
CREATE TABLE IF NOT EXISTS meeting_submitter_participants (
    meeting_id UUID NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
    submitter_id UUID NOT NULL REFERENCES helpdesk_submitters(id) ON DELETE RESTRICT,
    response VARCHAR(24) NOT NULL DEFAULT 'pending' CHECK (response IN ('pending','attending','not_attending','time_proposed')),
    proposed_start_at TIMESTAMPTZ,
    proposed_end_at TIMESTAMPTZ,
    response_comment TEXT NOT NULL DEFAULT '',
    responded_at TIMESTAMPTZ,
    PRIMARY KEY (meeting_id,submitter_id),
    CHECK ((proposed_start_at IS NULL AND proposed_end_at IS NULL) OR (proposed_start_at IS NOT NULL AND proposed_end_at > proposed_start_at))
);
CREATE INDEX IF NOT EXISTS idx_meeting_submitter ON meeting_submitter_participants(submitter_id,meeting_id);
CREATE TABLE IF NOT EXISTS meeting_external_participants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    meeting_id UUID NOT NULL REFERENCES meetings(id) ON DELETE CASCADE,
    company VARCHAR(255) NOT NULL DEFAULT '',
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    contact VARCHAR(500) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_meeting_external_meeting ON meeting_external_participants(meeting_id,created_at);
ALTER TABLE notifications ADD COLUMN IF NOT EXISTS meeting_id UUID REFERENCES meetings(id) ON DELETE RESTRICT;
CREATE INDEX IF NOT EXISTS idx_notifications_meeting ON notifications(meeting_id) WHERE meeting_id IS NOT NULL;
ALTER TABLE helpdesk_submitter_notifications ALTER COLUMN request_id DROP NOT NULL;
ALTER TABLE helpdesk_submitter_notifications ADD COLUMN IF NOT EXISTS meeting_id UUID REFERENCES meetings(id) ON DELETE RESTRICT;
ALTER TABLE helpdesk_submitter_notifications DROP CONSTRAINT IF EXISTS helpdesk_submitter_notifications_target_check;
ALTER TABLE helpdesk_submitter_notifications ADD CONSTRAINT helpdesk_submitter_notifications_target_check CHECK (request_id IS NOT NULL OR meeting_id IS NOT NULL);
CREATE INDEX IF NOT EXISTS idx_helpdesk_submitter_meeting_notifications ON helpdesk_submitter_notifications(meeting_id,created_at DESC) WHERE meeting_id IS NOT NULL;
GRANT SELECT,INSERT,UPDATE ON meetings TO defitracker_app;
GRANT SELECT,INSERT,UPDATE,DELETE ON meeting_internal_participants TO defitracker_app;
GRANT SELECT,INSERT,UPDATE,DELETE ON meeting_submitter_participants TO defitracker_app;
GRANT SELECT,INSERT,UPDATE,DELETE ON meeting_external_participants TO defitracker_app;
COMMIT;
