-- Разрешить приложению удалять только связи между заявками и задачами.
BEGIN;
GRANT DELETE ON helpdesk_request_tasks TO defitracker_app;
COMMIT;
