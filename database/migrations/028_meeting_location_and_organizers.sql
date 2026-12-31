-- Необязательное место проведения и организатор из кабинета Helpdesk.
BEGIN;
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS location_type VARCHAR(16) NOT NULL DEFAULT '';
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS location_details VARCHAR(1000) NOT NULL DEFAULT '';
ALTER TABLE meetings DROP CONSTRAINT IF EXISTS meetings_location_type_check;
ALTER TABLE meetings ADD CONSTRAINT meetings_location_type_check CHECK (location_type IN ('','place','call','video'));
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS created_by_submitter UUID REFERENCES helpdesk_submitters(id) ON DELETE RESTRICT;
ALTER TABLE meetings ALTER COLUMN created_by DROP NOT NULL;
ALTER TABLE meetings DROP CONSTRAINT IF EXISTS meetings_organizer_check;
ALTER TABLE meetings ADD CONSTRAINT meetings_organizer_check CHECK (num_nonnulls(created_by,created_by_submitter)=1);
CREATE INDEX IF NOT EXISTS idx_meetings_submitter_creator ON meetings(created_by_submitter,starts_at DESC);
COMMIT;
