# Администрирование баз данных DefiTracker

Команды рассчитаны на Windows PowerShell из корня репозитория `C:\Projects\DefiTracker`. PostgreSQL работает в Compose-сервисе `postgres`; административная роль — `defitracker_admin`, роль приложения — `defitracker_app`.

> Перед изменениями рабочей базы создавайте резервную копию. Не используйте `docker compose down -v`: эта команда удаляет постоянный том PostgreSQL.

## 1. Проверка подключения

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\l"
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT current_database(), current_user;"
```

Используйте `defitracker_admin` для административных SQL-команд. Роль `defitracker` не создаётся и для подключения не подходит.

## 2. Обновление текущей базы с демонстрационными данными

В текущей конфигурации используется одна база PostgreSQL — `defitracker`. В ней находятся демонстрационные данные. Отдельная база для выполнения этого обновления не нужна: миграции применяются непосредственно к `defitracker`, а существующие записи и идентификаторы сохраняются.

Перед обновлением сделайте резервную копию:

```powershell
New-Item -ItemType Directory -Force .\backups | Out-Null
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
$backupName = "defitracker-before-update-$stamp.sql"
docker compose exec postgres pg_dump -U defitracker_admin -d defitracker -f "/tmp/$backupName"
if ($LASTEXITCODE -ne 0) { throw "Не удалось создать резервную копию базы в контейнере" }
docker compose cp "postgres:/tmp/$backupName" ".\backups\$backupName"
if ($LASTEXITCODE -ne 0) { throw "Не удалось скопировать резервную копию на компьютер" }
```

Проверьте подключение и остановите backend на время изменения структуры:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT current_database(), current_user;"
docker compose stop backend
```

Для состояния базы, в котором миграции 010 и 011 уже применены, а 012 завершилась ошибкой подключения и 013 ещё не запускалась, выполните миграции 012–021 по порядку:

```powershell
$migrations = @(
    "012_helpdesk_status_normalization.sql",
    "013_helpdesk_multiple_requests_per_task.sql",
    "014_helpdesk_unlink_task.sql",
    "015_helpdesk_schema_normalization.sql",
    "016_helpdesk_attachment_delete.sql",
    "017_task_attachments.sql",
    "018_director_reports.sql",
    "019_meetings_and_participants.sql",
    "020_helpdesk_token_history.sql",
    "021_attachment_content_storage.sql"
)

foreach ($file in $migrations) {
    docker compose cp ".\database\migrations\$file" "postgres:/tmp/$file"
    if ($LASTEXITCODE -ne 0) {
        throw "Не удалось скопировать миграцию $file в контейнер PostgreSQL."
    }

    docker compose exec postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker -f "/tmp/$file"
    if ($LASTEXITCODE -ne 0) {
        throw "Ошибка миграции $file. Остановитесь и проверьте состояние базы; не запускайте следующие миграции."
    }
}

docker compose up -d --build backend
```

Миграция 021 добавляет содержимое файлов в таблицы вложений заметок и Helpdesk. Она специально останавливается без изменений, если в этих таблицах уже есть старые записи: нельзя подменять содержимое существующих файлов пустыми данными. В таком случае сохраните резервную копию и сначала восстановите содержимое этих вложений.

Не запускайте миграции повторно вслепую. Если часть миграций уже применялась, сначала проверьте структуру базы и пропустите уже выполненные изменения. Миграции 011 и некоторые более ранние изменения не предназначены для повторного выполнения.

Проверить, что составной первичный ключ пары заявка-задача сохранён, а старого уникального ограничения только на `task_id` больше нет:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT conname, contype FROM pg_constraint WHERE conrelid = 'helpdesk_request_tasks'::regclass ORDER BY conname;"
```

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
$backupName = "defitracker-$stamp.sql"
docker compose exec postgres pg_dump -U defitracker_admin -d defitracker -f "/tmp/$backupName"
if ($LASTEXITCODE -ne 0) { throw "Не удалось создать резервную копию базы" }
docker compose cp "postgres:/tmp/$backupName" ".\backups\$backupName"
if ($LASTEXITCODE -ne 0) { throw "Не удалось скопировать резервную копию на компьютер" }
```

Не коммитьте `.env`, дампы и пароли в Git.

## 8. Справочные значения статусов и приоритетов

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT t.typname AS enum_type, e.enumlabel AS value FROM pg_type t JOIN pg_enum e ON e.enumtypid = t.oid WHERE t.typname IN ('task_status', 'task_priority') ORDER BY t.typname, e.enumsortorder;"
```

Приоритеты: `undefined`, `low`, `normal`, `high`, `critical`. Статусы задач: `planned`, `in_progress`, `reassessment`, `testing`, `successful`, `not_relevant`.
