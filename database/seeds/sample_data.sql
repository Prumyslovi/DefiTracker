-- Optional local sample data. Run manually after bootstrap-admin; never executed by application startup.
-- Idempotent: existing sample records are not duplicated.
BEGIN;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM users WHERE is_active = TRUE) THEN
        RAISE EXCEPTION 'Create the first active user with bootstrap-admin before loading sample data';
    END IF;
END $$;

CREATE TEMP TABLE defitracker_seeded_tasks (
    id UUID PRIMARY KEY,
    status task_status NOT NULL
) ON COMMIT DROP;

WITH actor AS (
    SELECT id FROM users WHERE is_active = TRUE ORDER BY created_at, id LIMIT 1
), sample(title, description, status, priority, start_offset, due_offset) AS (
    VALUES
    ('DEMO · Подготовить еженедельный отчёт', 'Собрать показатели отдела и проверить итоговые цифры.', 'in_progress'::task_status, 'normal'::task_priority, -2, 2),
    ('DEMO · Проверить резервное копирование', 'Убедиться, что ночные копии завершились и тестовое восстановление проходит.', 'planned'::task_status, 'high'::task_priority, 1, 4),
    ('DEMO · Обновить карточки оборудования', 'Сверить инвентарные номера и актуальные места размещения.', 'planned'::task_status, 'undefined'::task_priority, 2, 8),
    ('DEMO · Проверить доступность сетевых принтеров', 'Проверить очереди печати и доступность устройств.', 'testing'::task_status, 'normal'::task_priority, -1, 1),
    ('DEMO · Подготовить тестовый стенд', 'Обновить тестовую среду перед следующей проверкой.', 'reassessment'::task_status, 'high'::task_priority, -1, 3),
    ('DEMO · Сверить список пользователей', 'Проверить актуальность учётных записей и прав доступа.', 'successful'::task_status, 'low'::task_priority, -7, -2),
    ('DEMO · Проверить обновления сервера', 'Оценить доступные обновления и согласовать окно обслуживания.', 'planned'::task_status, 'critical'::task_priority, 3, 7)
), inserted AS (
    INSERT INTO tasks(title, description, type, status, priority, created_by)
    SELECT s.title, s.description, 'standard', s.status, s.priority, a.id
    FROM sample s CROSS JOIN actor a
    WHERE NOT EXISTS (SELECT 1 FROM tasks t WHERE t.title = s.title)
    RETURNING id, title, status
)
INSERT INTO defitracker_seeded_tasks(id, status)
SELECT id, status FROM inserted;

INSERT INTO task_cycles(task_id, cycle_number, planned_start_date, planned_due_date, started_at, completed_at)
SELECT t.id, 1,
       (CURRENT_DATE + v.start_offset),
       (CURRENT_DATE + v.due_offset),
       CASE WHEN t.status IN ('in_progress','reassessment','testing','successful') THEN NOW() - INTERVAL '1 day' END,
       CASE WHEN t.status = 'successful' THEN NOW() - INTERVAL '2 hours' END
FROM defitracker_seeded_tasks t
JOIN tasks actual ON actual.id=t.id
JOIN (VALUES
 ('DEMO · Подготовить еженедельный отчёт',-2,2),
 ('DEMO · Проверить резервное копирование',1,4),
 ('DEMO · Обновить карточки оборудования',2,8),
 ('DEMO · Проверить доступность сетевых принтеров',-1,1),
 ('DEMO · Подготовить тестовый стенд',-1,3),
 ('DEMO · Сверить список пользователей',-7,-2),
 ('DEMO · Проверить обновления сервера',3,7)
) v(title,start_offset,due_offset) ON actual.title=v.title;

INSERT INTO task_assignees(task_id,user_id,assigned_by)
SELECT t.id,u.id,u.id
FROM defitracker_seeded_tasks t
CROSS JOIN (SELECT id FROM users WHERE is_active=TRUE ORDER BY created_at,id LIMIT 1) u
ON CONFLICT DO NOTHING;

INSERT INTO task_status_history(task_id,cycle_id,previous_status,new_status,changed_by,reason)
SELECT t.id,c.id,NULL,t.status,u.id,NULL
FROM defitracker_seeded_tasks t
JOIN task_cycles c ON c.task_id=t.id AND c.is_current=TRUE
CROSS JOIN (SELECT id FROM users WHERE is_active=TRUE ORDER BY created_at,id LIMIT 1) u;

WITH actor AS (
 SELECT id FROM users WHERE is_active=TRUE ORDER BY created_at,id LIMIT 1
), sample(title,description,interval_value,interval_unit,due_offset,lead_days) AS (
 VALUES
 ('DEMO · Ежемесячная проверка счетов','Проверить поступившие счета и передать их ответственному сотруднику.',1,'month',10,7),
 ('DEMO · Продление доступа к сервисам','Проверить даты продления и заранее согласовать необходимые действия.',3,'month',25,3)
), inserted AS (
 INSERT INTO regular_series(title,description,responsible_id,interval_value,interval_unit,next_due_date,created_by,reminder_days_before)
 SELECT s.title,s.description,a.id,s.interval_value,s.interval_unit,CURRENT_DATE+s.due_offset,a.id,s.lead_days
 FROM sample s CROSS JOIN actor a
 WHERE NOT EXISTS (SELECT 1 FROM regular_series r WHERE r.title=s.title)
 RETURNING id,responsible_id
)
INSERT INTO regular_series_assignees(series_id,user_id)
SELECT id,responsible_id FROM inserted
ON CONFLICT DO NOTHING;

COMMIT;
