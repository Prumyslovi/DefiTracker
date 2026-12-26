# Администрирование баз данных DefiTracker

Команды рассчитаны на Windows PowerShell из корня репозитория `C:\Projects\DefiTracker`. PostgreSQL работает в Compose-сервисе `postgres`; административная роль — `defitracker_admin`, роль приложения — `defitracker_app`.

> Перед изменениями рабочей базы создавайте резервную копию. Не используйте `docker compose down -v`: эта команда удаляет постоянный том PostgreSQL.

## 1. Проверка подключения

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\l"
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT current_database(), current_user;"
```

Используйте `defitracker_admin` для административных SQL-команд. Роль `defitracker` не создаётся и для подключения не подходит.

## 2. Миграции существующей базы

Сначала обновите репозиторий:

```powershell
git switch main
git pull --ff-only origin main
```

Применяйте только ещё не применённые миграции из `database/migrations` по возрастанию номера. Не запускайте повторно миграции, которые создают объекты без `IF NOT EXISTS`.

Для текущего состояния, когда миграции 010 и 011 уже успешно применены, а 012 завершилась ошибкой подключения и 013 ещё не запускалась, выполните только 012 и 013:

```powershell
docker compose stop backend
Get-Content .\database\migrations\012_helpdesk_status_normalization.sql -Raw | docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker
Get-Content .\database\migrations\013_helpdesk_multiple_requests_per_task.sql -Raw | docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker
docker compose up -d --build
```

Не запускайте 011 повторно: она создаёт функцию через `CREATE FUNCTION` и не предназначена для повторного выполнения. В предыдущей попытке 012 не применилась, поскольку была указана несуществующая роль `defitracker`; повторите её с `defitracker_admin`. Миграция 012 идемпотентна. Миграция 013 удаляет старое ограничение `UNIQUE(task_id)` у связей Helpdesk и создаёт индекс; её также можно повторить.

Если вы настраиваете другую базу с нуля, применяйте только отсутствующие в ней миграции по возрастанию номера. Не копируйте команды вслепую: сначала установите, какие изменения уже присутствуют в схеме.

Проверить, что уникального ограничения только на `task_id` больше нет:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT conname FROM pg_constraint WHERE conrelid = 'helpdesk_request_tasks'::regclass AND contype = 'u';"
```

Составной первичный ключ пары заявка-задача сохраняется.

## 3. Создание отдельной тестовой базы

Тестовая база создаётся внутри того же контейнера PostgreSQL. Рабочая база `defitracker` и её данные при этом не удаляются и не изменяются.

Сначала проверьте, существует ли тестовая база:

```powershell
docker exec defitracker-postgres psql -U defitracker_admin -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='defitracker_test'"
```

Если команда вернула `1`, база уже существует — не создавайте её повторно и не перезаписывайте. Если вывода нет, создайте пустую базу и перенесите в неё только структуру рабочей базы, без пользовательских данных:

```powershell
docker exec defitracker-postgres pg_dump -U defitracker_admin -d defitracker --schema-only --no-owner -f /tmp/defitracker-schema.sql
if ($LASTEXITCODE -ne 0) { throw "Не удалось выгрузить структуру рабочей базы" }

docker exec defitracker-postgres createdb -U defitracker_admin -O defitracker_admin defitracker_test
if ($LASTEXITCODE -ne 0) { throw "Не удалось создать тестовую базу" }

docker exec defitracker-postgres psql -U defitracker_admin -d defitracker_test -v ON_ERROR_STOP=1 -f /tmp/defitracker-schema.sql
if ($LASTEXITCODE -ne 0) { throw "Не удалось перенести структуру в тестовую базу" }

docker exec defitracker-postgres psql -U defitracker_admin -d postgres -c "GRANT CONNECT, TEMPORARY ON DATABASE defitracker_test TO defitracker_app"
docker exec defitracker-postgres psql -U defitracker_admin -d defitracker_test -c "GRANT USAGE ON SCHEMA public TO defitracker_app"
```

Выгрузка выполняется внутри контейнера, поэтому PowerShell не меняет кодировку SQL-файла. Права приложения сохраняются из структуры базы; дополнительные права выдаются соответствующими миграциями.

После создания базы примените отсутствующие миграции по порядку. Миграция 013 допускает повторный запуск:

```powershell
$files = @(
    "013_helpdesk_multiple_requests_per_task.sql",
    "014_helpdesk_unlink_task.sql",
    "015_helpdesk_schema_normalization.sql",
    "016_helpdesk_attachment_delete.sql",
    "017_task_attachments.sql",
    "018_director_reports.sql",
    "019_meetings_and_participants.sql",
    "020_helpdesk_token_history.sql"
)

foreach ($file in $files) {
    docker cp ".\database\migrations\$file" "defitracker-postgres:/tmp/$file"
    if ($LASTEXITCODE -ne 0) { throw "Не удалось скопировать $file" }

    docker exec defitracker-postgres psql -U defitracker_admin -d defitracker_test -v ON_ERROR_STOP=1 -f "/tmp/$file"
    if ($LASTEXITCODE -ne 0) { throw "Ошибка миграции $file" }
}
```

Чтобы backend подключался к тестовой базе только в текущем окне PowerShell:

```powershell
$env:DB_NAME = "defitracker_test"
docker compose up -d --build backend frontend
docker compose run --rm --no-deps backend bootstrap-admin
```

После создания администратора войдите в тестовую базу под учётной записью из корневого `.env`. В тестовой базе нет пользователей и рабочих записей, поскольку копировалась только структура.

Для возврата backend к рабочей базе в этом же окне выполните:

```powershell
$env:DB_NAME = "defitracker"
docker compose up -d --build backend frontend
```

Переключение `DB_NAME` не копирует и не удаляет данные. Не используйте `docker compose down -v`: эта команда удаляет постоянный том PostgreSQL.

## 4. Полная очистка тестовой базы с сохранением статусов и приоритетов

Статусы и приоритеты — PostgreSQL ENUM-типы `task_status` и `task_priority`, а не записи в таблицах-справочниках. Очистка таблиц ниже не удаляет стандартные значения ENUM и не меняет структуру схемы.

Сначала убедитесь, что подключение действительно идёт к тестовой базе:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker_test -c "SELECT current_database();"
```

Если результат — `defitracker_test`, очистите пользовательские данные:

```powershell
docker compose exec postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker_test -c "TRUNCATE TABLE auth_events, user_sessions, user_preferences, task_assignees, task_cycles, task_versions, task_events, task_status_history, task_comments, task_comment_versions, regular_series_assignees, regular_series_comments, regular_series_versions, regular_series_events, regular_occurrences, task_tags, tags, notifications, note_attachments, notes, helpdesk_request_attachments, helpdesk_request_events, helpdesk_request_tasks, helpdesk_submitter_notifications, helpdesk_requests, helpdesk_submitters, tasks, regular_series, users RESTART IDENTITY CASCADE;"
```

Операция удаляет учётные записи, задачи, историю, комментарии, серии, заметки, заявки, уведомления и остальные пользовательские записи. Она не удаляет ENUM-типы и их значения, таблицы, индексы, ограничения или роли PostgreSQL. Выполняйте её только для тестовой базы.

После очистки пользователей нет. Создайте первого администратора:

```powershell
docker compose run --rm --no-deps backend bootstrap-admin
```

Убедитесь, что в `.env` установлено `DB_NAME=defitracker_test`, иначе команда обратится к другой базе.

## 5. Загрузка стандартного тестового набора

После создания первого администратора можно загрузить небольшой тестовый набор:

```powershell
docker compose cp .\database\seeds\sample_data.sql postgres:/tmp/sample_data.sql
docker compose exec postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker_test -f /tmp/sample_data.sql
```

Seed создаёт двух демонстрационных пользователей, девять обычных задач, две серии счетов и шесть периодов этих серий (всего 15 демонстрационных задач с учётом экземпляров повторяющихся задач). Учётные записи: `demo.anna@defitracker.local` и `demo.maxim@defitracker.local`; пароль указан в README. Seed идемпотентен для собственных записей, запускается вручную и предназначен только для локальной/тестовой базы. Не запускайте его в рабочей базе.

## 6. Удаление тестовой базы

```powershell
docker compose exec postgres dropdb -U defitracker_admin --if-exists defitracker_test
```

Удаляется только база `defitracker_test`; рабочая база и Docker volume остаются.

## 7. Резервная копия

```powershell
New-Item -ItemType Directory -Force .\backups | Out-Null
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
docker compose exec -T postgres pg_dump -U defitracker_admin -d defitracker > ".\backups\defitracker-$stamp.sql"
```

Не коммитьте `.env`, дампы и пароли в Git.

## 8. Справочные значения статусов и приоритетов

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT t.typname AS enum_type, e.enumlabel AS value FROM pg_type t JOIN pg_enum e ON e.enumtypid = t.oid WHERE t.typname IN ('task_status', 'task_priority') ORDER BY t.typname, e.enumsortorder;"
```

Приоритеты: `undefined`, `low`, `normal`, `high`, `critical`. Статусы задач: `planned`, `in_progress`, `reassessment`, `testing`, `successful`, `not_relevant`.
