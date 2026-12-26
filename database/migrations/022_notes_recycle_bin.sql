-- Добавить мягкое удаление заметок и возможность восстановления администратором.
BEGIN;
ALTER TABLE notes
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS deleted_by UUID REFERENCES users(id) ON DELETE RESTRICT;
CREATE INDEX IF NOT EXISTS idx_notes_deleted_at
    ON notes(deleted_at DESC, id DESC)
    WHERE deleted_at IS NOT NULL;
COMMIT;
