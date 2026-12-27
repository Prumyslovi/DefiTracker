-- Необязательные демонстрационные данные для локальной базы. Запускаются вручную после создания администратора; приложение не выполняет этот файл автоматически.
-- Повторный запуск безопасен: уже созданные демонстрационные записи не дублируются.
BEGIN;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM users WHERE is_active = TRUE) THEN
        RAISE EXCEPTION 'Create the first active user with bootstrap-admin before loading sample data';
    END IF;
END $$;

-- Две демонстрационные учётные записи. Пароль Argon2id-хеширован и указан в README.
INSERT INTO users(email,password_hash,first_name,last_name,role,is_active)
VALUES
 ('demo.anna@defitracker.local','$argon2id$v=19$m=65536,t=3,p=2$RGVmaVRyYWNrZXJEZW1vMQ$2ZjpbCWIlJUYDlCeNLsPXQGYmoBl/4yXYORBQbRkugE','Анна','Соколова','user',TRUE),
 ('demo.maxim@defitracker.local','$argon2id$v=19$m=65536,t=3,p=2$RGVmaVRyYWNrZXJEZW1vMg$KIEE5uT/mL5909C1LJG/Z5X3zJlmqLPUn9hg3fsBnFc','Максим','Орлов','user',TRUE)
ON CONFLICT(email) DO NOTHING;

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
    ('DEMO · Обновить карточки оборудования', 'Сверить инвентарные номера и актуальные места размещения.', 'planned'::task_status, 'normal'::task_priority, 2, 8),
    ('DEMO · Проверить доступность сетевых принтеров', 'Проверить очереди печати и доступность устройств.', 'testing'::task_status, 'normal'::task_priority, -1, 1),
    ('DEMO · Подготовить тестовый стенд', 'Обновить тестовую среду перед следующей проверкой.', 'reassessment'::task_status, 'high'::task_priority, -1, 3),
    ('DEMO · Сверить список пользователей', 'Проверить актуальность учётных записей и прав доступа.', 'successful'::task_status, 'low'::task_priority, -7, -2),
    ('DEMO · Проверить обновления сервера', 'Оценить доступные обновления и согласовать окно обслуживания.', 'planned'::task_status, 'critical'::task_priority, 3, 7),
    ('DEMO · Проверить договор поставщика', 'Сверить условия договора и отметить изменения для согласования.', 'in_progress'::task_status, 'high'::task_priority, -3, 4),
    ('DEMO · Согласовать график обслуживания', 'Согласовать окно обслуживания оборудования с участниками команды.', 'planned'::task_status, 'normal'::task_priority, 5, 12)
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
 ('DEMO · Проверить обновления сервера',3,7),
 ('DEMO · Проверить договор поставщика',-3,4),
 ('DEMO · Согласовать график обслуживания',5,12)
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

-- Обновить названия серий, созданных предыдущей версией демонстрационных данных, без создания дубликатов.
UPDATE regular_series
SET title='DEMO · Счёт за интернет', description='Ежемесячная проверка и оплата счёта за интернет.',
    interval_value=1,interval_unit='month',next_due_date=CURRENT_DATE+10,reminder_days_before=5
WHERE title='DEMO · Ежемесячная проверка счетов';
UPDATE regular_series
SET title='DEMO · Счёт за обслуживание', description='Проверить и оплатить счёт за обслуживание оборудования.',
    interval_value=3,interval_unit='month',next_due_date=CURRENT_DATE+18,reminder_days_before=7
WHERE title='DEMO · Продление доступа к сервисам';

WITH actor AS (
 SELECT id FROM users WHERE is_active=TRUE ORDER BY created_at,id LIMIT 1
), sample(title,description,interval_value,interval_unit,due_offset,lead_days) AS (
 VALUES
 ('DEMO · Счёт за интернет','Ежемесячная проверка и оплата счёта за интернет.',1,'month',10,5),
 ('DEMO · Счёт за обслуживание','Проверить и оплатить счёт за обслуживание оборудования.',3,'month',18,7)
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


-- Распределить демонстрационные задачи между администратором и двумя демонстрационными пользователями.
WITH people AS (
 SELECT id, row_number() OVER (ORDER BY email) AS rn
 FROM users
 WHERE email IN ('demo.anna@defitracker.local','demo.maxim@defitracker.local')
), demo_tasks AS (
 SELECT id, row_number() OVER (ORDER BY title) AS rn
 FROM tasks
 WHERE title LIKE 'DEMO · %'
)
INSERT INTO task_assignees(task_id,user_id,assigned_by)
SELECT t.id,p.id,(SELECT id FROM users WHERE role='admin' AND is_active=TRUE ORDER BY created_at,id LIMIT 1)
FROM demo_tasks t
JOIN people p ON p.rn=((t.rn-1)%2)+1
ON CONFLICT DO NOTHING;

-- Две серии напоминаний о счетах. В каждой серии два завершённых периода и один предстоящий.
WITH actor AS (
 SELECT id FROM users WHERE role='admin' AND is_active=TRUE ORDER BY created_at,id LIMIT 1
), sample(title,description,interval_value,interval_unit,due_offset,lead_days) AS (
 VALUES
 ('DEMO · Счёт за интернет','Ежемесячная проверка и оплата счёта за интернет.',1,'month',10,5),
 ('DEMO · Счёт за обслуживание','Проверить и оплатить счёт за обслуживание оборудования.',3,'month',18,7)
)
INSERT INTO regular_series(title,description,responsible_id,interval_value,interval_unit,next_due_date,created_by,reminder_days_before)
SELECT s.title,s.description,a.id,s.interval_value,s.interval_unit,CURRENT_DATE+s.due_offset,a.id,s.lead_days
FROM sample s CROSS JOIN actor a
WHERE NOT EXISTS (SELECT 1 FROM regular_series r WHERE r.title=s.title);

INSERT INTO regular_series_assignees(series_id,user_id)
SELECT s.id,u.id
FROM regular_series s
CROSS JOIN users u
WHERE s.title IN ('DEMO · Счёт за интернет','DEMO · Счёт за обслуживание')
  AND u.email IN ('demo.anna@defitracker.local','demo.maxim@defitracker.local')
ON CONFLICT DO NOTHING;

CREATE TEMP TABLE defitracker_demo_occurrences (
 series_id UUID NOT NULL, series_title TEXT NOT NULL, period_number INTEGER NOT NULL,
 period_start DATE NOT NULL, period_due DATE NOT NULL, status task_status NOT NULL,
 task_title TEXT NOT NULL, task_id UUID
) ON COMMIT DROP;

INSERT INTO defitracker_demo_occurrences(series_id,series_title,period_number,period_start,period_due,status,task_title)
SELECT s.id,s.title,p.period_number,due_date-7,due_date,
       CASE WHEN p.period_number<3 THEN 'successful'::task_status ELSE 'planned'::task_status END,
       s.title||' — период '||LPAD(p.period_number::text,2,'0')
FROM regular_series s
CROSS JOIN (VALUES (1),(2),(3)) p(period_number)
CROSS JOIN LATERAL (
 SELECT (s.next_due_date - ((3-p.period_number) * s.interval_value *
   CASE s.interval_unit WHEN 'day' THEN INTERVAL '1 day' WHEN 'week' THEN INTERVAL '1 week'
   WHEN 'month' THEN INTERVAL '1 month' ELSE INTERVAL '1 year' END))::date AS due_date
) dates
WHERE s.title IN ('DEMO · Счёт за интернет','DEMO · Счёт за обслуживание');

INSERT INTO tasks(title,description,type,status,priority,created_by)
SELECT d.task_title,s.description,'regular',d.status,'normal',s.created_by
FROM defitracker_demo_occurrences d
JOIN regular_series s ON s.id=d.series_id
WHERE NOT EXISTS (SELECT 1 FROM tasks t WHERE t.title=d.task_title);

UPDATE defitracker_demo_occurrences d SET task_id=t.id
FROM tasks t WHERE t.title=d.task_title;

INSERT INTO task_cycles(task_id,cycle_number,planned_start_date,planned_due_date,started_at,completed_at)
SELECT d.task_id,1,d.period_start,d.period_due,
       CASE WHEN d.status='successful' THEN (d.period_start+1)::timestamp END,
       CASE WHEN d.status='successful' THEN (d.period_due-1)::timestamp END
FROM defitracker_demo_occurrences d
WHERE NOT EXISTS (SELECT 1 FROM task_cycles c WHERE c.task_id=d.task_id AND c.cycle_number=1);

INSERT INTO regular_occurrences(series_id,task_id,period_number,period_start,period_due,continuation)
SELECT series_id,task_id,1,period_start,period_due,'continued'
FROM defitracker_demo_occurrences d
WHERE period_number=1 AND NOT EXISTS (SELECT 1 FROM regular_occurrences o WHERE o.series_id=d.series_id AND o.period_number=1);

INSERT INTO regular_occurrences(series_id,task_id,previous_occurrence_id,period_number,period_start,period_due,continuation)
SELECT d.series_id,d.task_id,p.id,2,d.period_start,d.period_due,'continued'
FROM defitracker_demo_occurrences d
JOIN regular_occurrences p ON p.series_id=d.series_id AND p.period_number=1
WHERE d.period_number=2 AND NOT EXISTS (SELECT 1 FROM regular_occurrences o WHERE o.series_id=d.series_id AND o.period_number=2);

INSERT INTO regular_occurrences(series_id,task_id,previous_occurrence_id,period_number,period_start,period_due,continuation)
SELECT d.series_id,d.task_id,p.id,3,d.period_start,d.period_due,'pending'
FROM defitracker_demo_occurrences d
JOIN regular_occurrences p ON p.series_id=d.series_id AND p.period_number=2
WHERE d.period_number=3 AND NOT EXISTS (SELECT 1 FROM regular_occurrences o WHERE o.series_id=d.series_id AND o.period_number=3);

INSERT INTO task_status_history(task_id,cycle_id,previous_status,new_status,changed_by,created_at)
SELECT d.task_id,c.id,h.previous_status,h.new_status,s.created_by,
       d.period_start::timestamptz + h.step_no * INTERVAL '1 day'
FROM defitracker_demo_occurrences d
JOIN task_cycles c ON c.task_id=d.task_id AND c.is_current=TRUE
JOIN regular_series s ON s.id=d.series_id
CROSS JOIN (VALUES
 (0,NULL::task_status,'planned'::task_status),
 (1,'planned'::task_status,'in_progress'::task_status),
 (2,'in_progress'::task_status,'testing'::task_status),
 (3,'testing'::task_status,'successful'::task_status)
) h(step_no,previous_status,new_status)
WHERE d.period_number<3
  AND NOT EXISTS (SELECT 1 FROM task_status_history x WHERE x.task_id=d.task_id AND x.new_status=h.new_status);

INSERT INTO task_status_history(task_id,cycle_id,previous_status,new_status,changed_by,created_at)
SELECT d.task_id,c.id,NULL,'planned',s.created_by,d.period_start::timestamptz
FROM defitracker_demo_occurrences d
JOIN task_cycles c ON c.task_id=d.task_id AND c.is_current=TRUE
JOIN regular_series s ON s.id=d.series_id
WHERE d.period_number=3
  AND NOT EXISTS (SELECT 1 FROM task_status_history x WHERE x.task_id=d.task_id);

INSERT INTO task_assignees(task_id,user_id,assigned_by)
SELECT d.task_id,u.id,s.created_by
FROM defitracker_demo_occurrences d
JOIN regular_series s ON s.id=d.series_id
JOIN regular_series_assignees a ON a.series_id=s.id
JOIN users u ON u.id=a.user_id
ON CONFLICT DO NOTHING;

COMMIT;
