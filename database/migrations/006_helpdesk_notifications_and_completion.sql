BEGIN;

ALTER TABLE note_attachments ADD COLUMN IF NOT EXISTS data BYTEA;
ALTER TABLE helpdesk_request_attachments ADD COLUMN IF NOT EXISTS data BYTEA;

CREATE OR REPLACE FUNCTION complete_helpdesk_request_when_tasks_finish()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    linked_request RECORD;
BEGIN
    IF NEW.status <> 'successful' OR OLD.status = NEW.status THEN
        RETURN NEW;
    END IF;

    -- Завершение всех связанных задач закрывает заявку, даже если её повторное рассмотрение было отложено.
    -- Явный отказ остаётся окончательным решением и автоматически не переопределяется.
    FOR linked_request IN
        SELECT q.id, q.submitter_id, q.status
        FROM helpdesk_request_tasks l
        JOIN helpdesk_requests q ON q.id = l.request_id
        WHERE l.task_id = NEW.id
          AND q.status IN ('accepted', 'deferred', 'under_review')
          AND EXISTS (
              SELECT 1 FROM helpdesk_request_tasks x
              WHERE x.request_id = q.id
          )
          AND NOT EXISTS (
              SELECT 1
              FROM helpdesk_request_tasks x
              JOIN tasks t ON t.id = x.task_id
              WHERE x.request_id = q.id AND t.status <> 'successful'
          )
        FOR UPDATE OF q
    LOOP
        UPDATE helpdesk_requests
        SET status = 'completed', completed_at = NOW(), updated_at = NOW()
        WHERE id = linked_request.id AND status = linked_request.status;

        IF FOUND THEN
            INSERT INTO helpdesk_request_events(request_id, event_type, old_value, new_value)
            VALUES (
                linked_request.id,
                'completed_automatically',
                jsonb_build_object('status', linked_request.status),
                '{"status":"completed"}'::jsonb
            );

            INSERT INTO helpdesk_submitter_notifications(submitter_id, request_id, title, message)
            VALUES (
                linked_request.submitter_id,
                linked_request.id,
                'Заявка выполнена',
                'Все задачи, связанные с заявкой, успешно завершены.'
            );
        END IF;
    END LOOP;

    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS trg_complete_helpdesk_request ON tasks;
CREATE TRIGGER trg_complete_helpdesk_request
AFTER UPDATE OF status ON tasks
FOR EACH ROW EXECUTE FUNCTION complete_helpdesk_request_when_tasks_finish();

GRANT SELECT, INSERT, UPDATE ON helpdesk_submitter_notifications TO defitracker_app;
REVOKE DELETE ON helpdesk_submitter_notifications FROM defitracker_app;

COMMIT;
