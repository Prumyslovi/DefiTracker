-- Разрешить удаление вложений заявок через проверенный интерфейс приложения.
BEGIN;
GRANT DELETE ON helpdesk_request_attachments TO defitracker_app;
COMMIT;
