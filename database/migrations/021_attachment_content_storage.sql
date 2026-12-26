-- Добавить хранение содержимого файлов заметок и заявок Helpdesk.
-- Старые записи не удаляются: при наличии вложений без содержимого миграция
-- останавливается целиком, чтобы не создавать недоступные или пустые файлы.
BEGIN;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM note_attachments) THEN
        RAISE EXCEPTION
            'В note_attachments уже есть записи. Сначала необходимо восстановить содержимое старых файлов.';
    END IF;

    IF EXISTS (SELECT 1 FROM helpdesk_request_attachments) THEN
        RAISE EXCEPTION
            'В helpdesk_request_attachments уже есть записи. Сначала необходимо восстановить содержимое старых файлов.';
    END IF;
END;
$$;

ALTER TABLE note_attachments
    ADD COLUMN data BYTEA NOT NULL;

ALTER TABLE helpdesk_request_attachments
    ADD COLUMN data BYTEA NOT NULL;

COMMIT;
