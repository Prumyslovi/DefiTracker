-- Обеспечить хранение содержимого файлов заметок и заявок Helpdesk.
-- Существующие данные сохраняются. Если есть вложения без содержимого,
-- миграция останавливается целиком, не подменяя файлы пустыми значениями.
BEGIN;

ALTER TABLE note_attachments
    ADD COLUMN IF NOT EXISTS data BYTEA;

ALTER TABLE helpdesk_request_attachments
    ADD COLUMN IF NOT EXISTS data BYTEA;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM note_attachments WHERE data IS NULL) THEN
        RAISE EXCEPTION
            'В note_attachments есть файлы без содержимого. Восстановите их до установки ограничения NOT NULL.';
    END IF;

    IF EXISTS (SELECT 1 FROM helpdesk_request_attachments WHERE data IS NULL) THEN
        RAISE EXCEPTION
            'В helpdesk_request_attachments есть файлы без содержимого. Восстановите их до установки ограничения NOT NULL.';
    END IF;
END;
$$;

ALTER TABLE note_attachments
    ALTER COLUMN data SET NOT NULL;

ALTER TABLE helpdesk_request_attachments
    ALTER COLUMN data SET NOT NULL;

COMMIT;
