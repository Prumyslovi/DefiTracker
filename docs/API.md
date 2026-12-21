# DefiTracker API

Все API-маршруты находятся под префиксом \`/api/v1\`. Для защищённых маршрутов требуется заголовок \`Authorization: Bearer <access_token>\`.

Временные метки передаются как ISO 8601. Календарные даты передаются и принимаются в формате \`YYYY-MM-DD\`. Для календарной даты фактического начала работ используется часовой пояс \`Europe/Moscow\`.

## Задачи

- \`GET /tasks\` — список доступных задач. Фильтры: \`status\`, \`priority\`, \`type\`, \`search\`, \`assigned_to\`, \`include_archived=true\`.
- \`POST /tasks\` — создать задачу. Поля: \`title\`, \`description\`, \`priority\`, \`planned_start_date\`, \`planned_due_date\`, \`assignee_ids\`.
- \`GET /tasks/:id\` и \`PATCH /tasks/:id\` — получить и изменить задачу.
- \`POST /tasks/:id/status\` — сменить статус. Тело: \`{"status":"in_progress","reason":""}\`.
- \`POST /tasks/:id/archive\` и \`POST /tasks/:id/unarchive\` — архивировать задачу или вернуть её.
- \`GET /tasks/:id/history?limit=50&cursor=\` — история с курсорной пагинацией.
- \`GET /tasks/:id/comments?limit=50&cursor=\` — комментарии с курсорной пагинацией.
- \`POST /tasks/:id/comments\` — добавить комментарий. Тело: \`{"content":"Текст комментария"}\`.
- \`PATCH /tasks/comments/:comment_id\` — изменить собственный комментарий; администратор может изменить любой.

Размер страницы задач, истории, комментариев и уведомлений — от 1 до 100 записей. По умолчанию возвращается 25 задач и 50 записей истории/комментариев. Используется keyset pagination: следующий запрос передаёт полученный \`next_cursor\`. Система не загружает весь список или всю историю одним запросом.

### Даты выполнения

- \`created_at\` — момент создания задачи.
- \`planned_start_date\` — плановая дата начала.
- \`planned_due_date\` — плановый срок.
- \`working_started_at\` — точный момент фактического начала текущего цикла.
- \`working_started_date\` — календарная дата начала текущего цикла в \`YYYY-MM-DD\`.
- \`completed_at\` — момент завершения текущего цикла.

Пример: задачу создали 11 декабря со статусом \`planned\`, а 14 декабря впервые перевели в \`in_progress\`. \`created_at\` останется от 11 декабря, а \`working_started_date\` будет \`2026-12-14\`. Именно это поле показывается на карточке как «Начало работ».

При возврате из \`successful\` создаётся новый цикл. Начало нового цикла становится текущей датой; даты предыдущего цикла остаются в БД и не перезаписываются.

### Статусы

- \`planned\` → \`in_progress\`, \`not_relevant\`.
- \`in_progress\` → \`reassessment\`, \`testing\`, \`not_relevant\`.
- \`reassessment\` → \`in_progress\`, \`testing\`, \`not_relevant\`.
- \`testing\` → \`in_progress\`, \`reassessment\`, \`successful\`, \`not_relevant\`.
- \`successful\` → \`in_progress\` только с причиной возврата и созданием нового цикла.
- \`not_relevant\` — конечный статус.

Для \`not_relevant\` и возврата из \`successful\` обязательна причина. Повторный запрос с уже установленным статусом не создаёт лишнее событие.

### Доступ

Администратор видит все задачи. Пользователь видит задачи, которые создал или в которых назначен исполнителем. Создатель и администратор меняют основные поля и добавляют исполнителей. Исполнитель может менять статус и комментировать задачу. Пользователь редактирует только собственные комментарии; администратор — любые. Архивировать и возвращать задачу может её создатель или администратор.

## Пользователи

- \`GET /users?search=&limit=50&page=1\` — список пользователей (администратор).
- \`POST /users\` — создать учётную запись с ролью \`user\` (администратор).
- \`GET /users/me\`, \`PATCH /users/me/profile\`, \`PATCH /users/me/password\` — свой профиль и пароль.
- \`GET /users/:id\`, \`PATCH /users/:id/profile\` — просмотр и редактирование профиля.
- \`PATCH /users/:id/access\` — изменение роли или блокировка (администратор).
- \`PATCH /users/:id/password\` — сброс пароля (администратор).

Пароль — от 12 до 128 символов. При смене пароля, блокировке или смене роли refresh-сессии пользователя отзываются. Для каждого защищённого запроса backend также проверяет актуальную активность и роль пользователя в PostgreSQL, поэтому блокировка и понижение роли действуют сразу, а не после истечения access JWT. Нельзя отключить или понизить роль последнего активного администратора. Публичной регистрации нет.

### Первый администратор

Задайте в окружении backend-контейнера \`BOOTSTRAP_ADMIN_EMAIL\`, \`BOOTSTRAP_ADMIN_PASSWORD\`, \`BOOTSTRAP_ADMIN_FIRST_NAME\`, \`BOOTSTRAP_ADMIN_LAST_NAME\`, затем один раз выполните:

\`\`\`powershell
docker compose run --rm --no-deps backend bootstrap-admin
\`\`\`

Команда создаёт первого администратора транзакционно и записывает audit event. Если администратор уже существует, повторное создание запрещено.

## Повторяющиеся задачи

- \`GET /recurring\` — серии, доступные пользователю.
- \`POST /recurring\` — создать серию: \`title\`, \`description\`, \`responsible_id\`, \`interval_value\`, \`interval_unit\` (\`day\`, \`week\`, \`month\`, \`year\`), \`next_due_date\`, \`assignee_ids\`.
- \`PATCH /recurring/:id/status\` — \`active\`, \`paused\` или \`stopped\`. Остановленную серию нельзя возобновить.
- \`GET /recurring/:id/occurrences\` — экземпляры серии.
- \`PATCH /recurring/occurrences/:occurrence_id/continuation\` — после завершения экземпляра выбрать \`continued\` или \`skipped\`.

Фоновый обработчик проверяет серии раз в минуту и генерирует не более 100 задач за один проход. Каждый экземпляр — обычная задача типа \`regular\` со своим циклом, исполнителями, историей и уведомлениями. Пока у серии есть экземпляр со статусом \`pending\`, следующий не создаётся. \`continued\` переносит срок на следующий интервал; \`skipped\` ставит серию на паузу.

## Уведомления

- \`GET /notifications?limit=50&cursor=&unread_only=true\` — лента уведомлений и \`unread_count\`.
- \`PATCH /notifications/:id/read\` — отметить уведомление прочитанным.
- \`PATCH /notifications/read-all\` — отметить все уведомления прочитанными.

Уведомления создаются при назначении исполнителя, смене статуса и генерации экземпляра повторяющейся задачи. Фоновая проверка создаёт напоминание за день до срока и при просрочке; одинаковое напоминание на одну дату не дублируется.

## Аналитика

- \`GET /analytics/dashboard?from=YYYY-MM-DD&to=YYYY-MM-DD\`.

Период включительный, по умолчанию — последние 30 календарных дней. Максимальный диапазон — 367 календарных дней. Возвращаются открытые и просроченные задачи, созданные задачи и завершённые циклы за период, средняя длительность завершённых циклов, распределения по статусам и приоритетам. Пользователь получает аналитику только по доступным ему задачам; администратор — по всем. Архивные задачи исключены.

### Применение миграций на существующей базе

Новая база получает актуальную структуру из `database/init/001_schema.sql`. Для уже существующего Docker volume миграции выполняются вручную и только один раз. Перед изменением схемы сделайте резервную копию.

В PowerShell из корня репозитория:

```powershell
docker compose stop backend

docker compose cp .\database\migrations\003_task_priority_unspecified.sql postgres:/tmp/003_task_priority_unspecified.sql
docker compose exec postgres psql -U defitracker_admin -d defitracker -f /tmp/003_task_priority_unspecified.sql

docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='regular_series' AND column_name='reminder_days_before') AS migration_004_applied;"
```

Если запрос вернул `false`, примените миграцию 004:

```powershell
docker compose cp .\database\migrations\004_recurring_series_management.sql postgres:/tmp/004_recurring_series_management.sql
docker compose exec postgres psql -U defitracker_admin -d defitracker -f /tmp/004_recurring_series_management.sql
```

После успешного применения:

```powershell
docker compose up -d --build
docker compose ps
docker compose logs --since=10m backend
```

Миграция 003 допускает повторный запуск. Миграцию 004 повторно не запускайте: она создаёт колонку и таблицу без `IF NOT EXISTS`. Для новой БД обе миграции уже учтены в init-схеме и вручную не нужны.

## Производительность

Списки и история отдаются ограниченными страницами с курсорами. Полнотекстовый поиск выполняется PostgreSQL по русскому текстовому индексу. Основные записи, версии и события сохраняются транзакционно. Фоновая генерация использует \`SKIP LOCKED\` и advisory locks, чтобы несколько экземпляров backend не создавали одну задачу дважды.

Дополнительные индексы для уже созданной БД находятся в \`database/migrations/001_performance_indexes.sql\`. Скрипт выполняется отдельно, без общей транзакции, от имени владельца БД или администратора. Индексы создаются через \`CONCURRENTLY\`: обычные операции записи не блокируются на всё время построения, но само создание расходует CPU и диск, поэтому его следует запускать в период умеренной нагрузки.
