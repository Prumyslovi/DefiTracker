-- Фактическое присутствие на встрече отдельно от предварительного ответа.
BEGIN;
ALTER TABLE meeting_internal_participants ADD COLUMN IF NOT EXISTS attended BOOLEAN;
ALTER TABLE meeting_submitter_participants ADD COLUMN IF NOT EXISTS attended BOOLEAN;
ALTER TABLE meeting_external_participants ADD COLUMN IF NOT EXISTS attended BOOLEAN;
COMMIT;
