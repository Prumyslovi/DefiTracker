-- Добавить текстовый итог встречи. Существующие встречи получают пустое значение.
BEGIN;
ALTER TABLE meetings ADD COLUMN IF NOT EXISTS outcome TEXT NOT NULL DEFAULT '';
COMMIT;
