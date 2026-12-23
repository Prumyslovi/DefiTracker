# Администрирование баз данных DefiTracker

Команды рассчитаны на Windows PowerShell из корня репозитория `C:\Projects\DefiTracker`. PostgreSQL работает в Compose-сервисе `postgres`; административная роль — `defitracker_admin`, роль приложения — `defitracker_app`.

> Перед изменениями рабочей базы создавайте резервную копию. Не используйте `docker compose down -v`: эта команда удаляет постоянный том PostgreSQL.

## 1. Подключение и просмотр данных

Общий шаблон SQL-запроса для просмотра строк таблицы:

```sql
SELECT * FROM <имя_таблицы>;
```

Конкретный пример — просмотр пользователей:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT * FROM users;"
```

Проверить текущую базу и роль:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT current_database(), current_user;"
```

Посмотреть список баз, таблиц и ролей PostgreSQL:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\l"
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\dt"
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\du"
```

Посмотреть структуру таблицы задач:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\d+ tasks"
```

Используйте `defitracker_admin` для административных SQL-команд. Роль `defitracker` не создаётся и для подключения не подходит.

## 2. Миграции существующей базы

При первичной установке на чистую базу Docker применяет актуальную схему из `database/init/001_schema.sql`. Файлы `database/migrations` не нужно запускать поверх этой схемы: они предназначены для обновления ранее созданных баз.

При обновлении существующей базы:

1. Сделайте резервную копию.
2. Обновите репозиторий до нужной стабильной версии.
3. Остановите backend.
4. Определите, какие изменения уже есть в базе.
5. Примените только отсутствующие миграции из `database/migrations` строго по возрастанию номера.
6. Проверьте запуск backend и журналы.

Получение обновлений:

```powershell
git switch main
git pull --ff-only origin main
```

Остановить backend:

```powershell
docker compose stop backend
```

Шаблон применения одной миграции из PowerShell:

```powershell
Get-Content .\database\migrations\<ИМЯ_ФАЙЛА>.sql -Raw | docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker
```

Пример применения миграции 013, если она ещё не применялась:

```powershell
Get-Content .\database\migrations\013_helpdesk_multiple_requests_per_task.sql -Raw | docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker
```

После успешного применения всех необходимых миграций:

```powershell
docker compose up -d --build
docker compose ps
docker compose logs --since=5m --tail=200 backend
```

Не запускайте миграцию повторно, если она не рассчитана на повторное выполнение. В частности, миграция, создающая функцию через `CREATE FUNCTION` без `OR REPLACE`, не должна выполняться второй раз. Не ориентируйтесь только на номер последней миграции в Git: проверьте фактическое состояние базы.

Проверить уникальные ограничения связей Helpdesk с задачами:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT conname FROM pg_constraint WHERE conrelid = 'helpdesk_request_tasks'::regclass AND contype = 'u';"
```

Составной первичный ключ пары заявка-задача сохраняется; отдельного ограничения уникальности только по `task_id` быть не должно.

## 3. Создание отдельной тестовой базы

Тестовая база должна быть отдельной от рабочей. Сначала обновите рабочую схему всеми необходимыми миграциями. Затем выгрузите структуру без пользовательских данных:

```powershell
docker compose exec -T postgres pg_dump -U defitracker_admin -d defitracker --schema-only --no-owner -f /tmp/defitracker-schema.sql
docker compose exec postgres createdb -U defitracker_admin -O defitracker_admin defitracker_test
docker compose exec postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker_test -f /tmp/defitracker-schema.sql
```

Выгрузка сохраняет команды выдачи и отзыва прав, поэтому не добавляйте тестовой роли приложения расширенные права вручную. Роли `defitracker_admin` и `defitracker_app` создаются при первичной инициализации PostgreSQL и доступны всем базам этого экземпляра.

Чтобы backend подключался к тестовой базе, измените в корневом `.env`:

```env
DB_NAME=defitracker_test
```

Пересоздайте backend:

```powershell
docker compose up -d --force-recreate backend
docker compose logs --tail=100 backend
```

Для возврата на рабочую базу установите `DB_NAME=defitracker` и повторите команду. Изменение `DB_NAME` само по себе не копирует и не удаляет данные.

Перед тестированием обязательно проверьте целевую базу:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker_test -c "SELECT current_database();"
```

## 4. Очистка тестовой базы с сохранением схемы

Статусы и приоритеты — PostgreSQL ENUM-типы `task_status` и `task_priority`, а не записи в таблицах-справочниках. Очистка пользовательских таблиц не удаляет стандартные значения ENUM и не меняет структуру схемы.

Сначала убедитесь, что backend направлен в тестовую базу и что запрос выполняется к ней:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker_test -c "SELECT current_database();"
```

Если результат — `defitracker_test`, очистите пользовательские данные:

```powershell
docker compose exec postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker_test -c "TRUNCATE TABLE auth_events, user_sessions, user_preferences, task_assignees, task_cycles, task_versions, task_events, task_status_history, task_comments, task_comment_versions, regular_series_assignees, regular_series_comments, regular_series_versions, regular_series_events, regular_occurrences, task_tags, tags, notifications, note_attachments, notes, helpdesk_request_attachments, helpdesk_request_events, helpdesk_request_tasks, helpdesk_submitter_notifications, helpdesk_requests, helpdesk_submitters, tasks, regular_series, users RESTART IDENTITY CASCADE;"
```

Операция удаляет учётные записи, задачи, историю, комментарии, серии, заметки, заявки, уведомления и остальные пользовательские записи. Она не удаляет ENUM-типы, таблицы, индексы, ограничения или роли PostgreSQL. Выполняйте её только для тестовой базы.

После очистки пользователей нет. Создайте первого администратора:

```powershell
docker compose run --rm --no-deps backend bootstrap-admin
```

Перед запуском проверьте, что в `.env` установлено `DB_NAME=defitracker_test`, иначе команда обратится к другой базе.

## 5. Загрузка стандартного тестового набора

После создания первого администратора можно загрузить небольшой тестовый набор:

```powershell
docker compose cp .\database\seeds\sample_data.sql postgres:/tmp/sample_data.sql
docker compose exec postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker_test -f /tmp/sample_data.sql
```

Seed создаёт двух демонстрационных пользователей, девять обычных задач, две серии счетов и шесть периодов этих серий. Учётные записи: `demo.anna@defitracker.local` и `demo.maxim@defitracker.local`; пароль указан в README. Seed запускается вручную и предназначен только для локальной или отдельной тестовой базы. Не запускайте его в рабочей базе.

## 6. Удаление тестовой базы

Перед удалением остановите backend, если он подключён к тестовой базе:

```powershell
docker compose stop backend
docker compose exec postgres dropdb -U defitracker_admin --if-exists defitracker_test
```

Удаляется только база `defitracker_test`; рабочая база и Docker volume остаются. Верните `DB_NAME=defitracker` в `.env` и запустите backend:

```powershell
docker compose up -d backend
```

## 7. Резервное копирование

Создайте каталог для копий:

```powershell
New-Item -ItemType Directory -Force .\backups | Out-Null
```

Создание полной резервной копии в переносимом формате PostgreSQL:

```powershell
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
docker compose exec -T postgres pg_dump -U defitracker_admin -d defitracker -Fc -f /tmp/defitracker-backup.dump
docker compose cp postgres:/tmp/defitracker-backup.dump ".\backups\defitracker-$stamp.dump"
docker compose exec postgres rm -f /tmp/defitracker-backup.dump
```

Проверить список копий:

```powershell
Get-ChildItem .\backups
```

Не коммитьте `.env`, дампы и пароли в Git. Храните резервные копии также на отдельном носителе или другом сервере.

## 8. Восстановление из резервной копии

Восстановление заменяет содержимое целевой базы. Убедитесь, что выбран правильный файл, и остановите backend:

```powershell
docker compose stop backend
docker compose cp .\backups\ИМЯ-КОПИИ.dump postgres:/tmp/defitracker-restore.dump
docker compose exec postgres pg_restore -U defitracker_admin -d defitracker --clean --if-exists --no-owner /tmp/defitracker-restore.dump
docker compose exec postgres rm -f /tmp/defitracker-restore.dump
docker compose up -d backend
docker compose logs --tail=100 backend
```

Копия содержит структуру, данные и права объектов базы. Параметр `--no-owner` не пытается назначить владельцами объектов системные учётные записи с исходного сервера; команды выдачи прав сохраняются.

Перед восстановлением на рабочем сервере убедитесь, что роли проекта существуют. На стандартной установке они создаются автоматически при инициализации PostgreSQL.

## 9. Справочные значения статусов и приоритетов

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT t.typname AS enum_type, e.enumlabel AS value FROM pg_type t JOIN pg_enum e ON e.enumtypid = t.oid WHERE t.typname IN ('task_status', 'task_priority') ORDER BY t.typname, e.enumsortorder;"
```

Приоритеты: `undefined`, `low`, `normal`, `high`, `critical`. Статусы задач: `planned`, `in_progress`, `reassessment`, `testing`, `successful`, `not_relevant`.
