# Администрирование баз данных DefiTracker

Команды рассчитаны на Windows PowerShell из корня репозитория `C:\Projects\DefiTracker`. PostgreSQL работает в Compose-сервисе `postgres`; административная роль — `defitracker_admin`, роль приложения — `defitracker_app`.

> В текущем окружении используется одна база `defitracker` с тестовыми данными. Не создавайте отдельную `defitracker_test` и не переключайте `DB_NAME`. Не выполняйте `docker compose down -v`: эта команда удаляет постоянный том PostgreSQL.

## 1. Подключение и просмотр данных

Проверить текущую базу и роль:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT current_database(), current_user;"
```

Просмотр пользователей:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT * FROM users;"
```

Список таблиц, ролей и структура таблицы задач:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\dt"
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\du"
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\d+ tasks"
```

Используйте `defitracker_admin` для административных SQL-команд. Роль `defitracker` не создаётся.

## 2. Резервная копия перед обновлением

Создайте каталог и снимите полную резервную копию:

```powershell
New-Item -ItemType Directory -Force .\backups | Out-Null
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
$backupName = "defitracker-before-update-$stamp.dump"
docker compose exec -T postgres pg_dump -U defitracker_admin -d defitracker -Fc -f "/tmp/$backupName"
if ($LASTEXITCODE -ne 0) { throw "Не удалось создать резервную копию базы" }
docker compose cp "postgres:/tmp/$backupName" ".\backups\$backupName"
if ($LASTEXITCODE -ne 0) { throw "Не удалось скопировать резервную копию на компьютер" }
```

Убедитесь, что файл появился в `.\backups`. Не коммитьте резервные копии, `.env` и пароли в Git.

## Важно: чистая установка и перенос актуальной базы

- На новом пустом Docker volume начальная схема создаётся из `database/init/001_schema.sql`. Не запускайте после этого файлы `database/migrations` вручную.
- Если вы восстановили дамп с текущей рабочей базы, миграции, которые уже были применены на исходном компьютере, находятся в восстановленной схеме. Не применяйте их повторно.
- В предыдущем рабочем окружении миграции 014 и 016–024 применены; изменения 012, 013 и 015 уже отражены в схеме. Миграция 025 добавляет статус `completed` для завершённых встреч. Миграция 026 добавляет отдельные отметки фактического присутствия для сотрудников, заявителей Helpdesk и внешних участников. При переносе актуального дампа повторно запускать уже применённые миграции не нужно.
- Миграции не следует запускать только по принципу «выполнить все файлы из каталога». Сначала определите версию исходной базы и проверьте наличие объектов, которые добавляет конкретная миграция. Если состояние неоднозначно — остановитесь и сделайте резервную копию.

Для переноса на другой компьютер используйте [руководство по продолжению разработки](DEVELOPMENT_HANDOFF.md): там отдельно описаны чистая база и восстановление существующего дампа.

## 3. Обновление существующей базы

Сначала проверьте подключение и остановите backend:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT current_database(), current_user;"
docker compose stop backend
```

Не ориентируйтесь только на номер последней миграции в Git: локальная база могла быть обновлена частично. Перед каждым запуском проверьте фактическую схему и состояние конкретной миграции. Не запускайте следующий файл, если предыдущий завершился ошибкой.

Если миграции 012–021 ещё не применены, выполните их строго по порядку, затем недостающие 022–029:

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
    "021_attachment_content_storage.sql",
    "022_notes_recycle_bin.sql",
    "023_meeting_outcome.sql",
    "024_task_testing_timestamp.sql",
    "025_meetings_completion.sql",
    "026_meeting_attendance.sql",
    "027_user_availability.sql",
    "028_meeting_location_and_organizers.sql",
    "029_helpdesk_revoke_permissions.sql"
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
```

Миграция 021 может остановиться, если в таблицах вложений уже есть старые записи без сохранённого содержимого. Не обходите такую проверку и не удаляйте существующие вложения: сначала разберите состояние данных и резервную копию.

Миграция 023 добавляет текстовое поле итога встречи с пустым значением по умолчанию. Миграция 024 добавляет дату передачи задачи на тестирование и заполняет её по истории переходов. Для задач, которые никогда не передавались на тестирование, пустая дата является нормальным состоянием.

После успешного применения всех отсутствующих миграций:

```powershell
docker compose up -d --build backend frontend
docker compose ps
docker compose logs --since=5m --tail=200 backend
```

Не запускайте миграции повторно вслепую. Если часть уже применена, пропустите её. При ошибке остановитесь и проверьте базу, не запускайте следующие файлы.

## 4. Проверка связей Helpdesk

Проверить ограничения связи заявок и задач:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT conname, contype FROM pg_constraint WHERE conrelid = 'helpdesk_request_tasks'::regclass ORDER BY conname;"
```

Составной ключ пары заявка-задача должен сохраняться; отдельного ограничения уникальности только по `task_id` быть не должно.

## 5. Тестовые данные в текущей базе

Файл `database/seeds/sample_data.sql` запускается вручную и предназначен только для локальной базы `defitracker` с тестовыми данными. Перед запуском проверьте `SELECT current_database();`. Не запускайте seed на рабочем сервере.

```powershell
docker compose cp .\database\seeds\sample_data.sql postgres:/tmp/sample_data.sql
docker compose exec postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker -f /tmp/sample_data.sql
```

Seed создаёт двух демонстрационных пользователей, девять обычных задач, две серии счетов и шесть периодов этих серий. Учётные записи: `demo.anna@defitracker.local` и `demo.maxim@defitracker.local`; пароль указан в README. Seed идемпотентен для собственных записей и не перезаписывает существующие учётные записи.

## 6. Восстановление из резервной копии

Восстановление заменяет содержимое базы. Выполняйте его только после проверки имени файла и целевой базы. Остановите backend и скопируйте дамп в контейнер:

```powershell
docker compose stop backend
docker compose cp .\backups\ИМЯ-КОПИИ.dump postgres:/tmp/defitracker-restore.dump
docker compose exec postgres pg_restore -U defitracker_admin -d defitracker --clean --if-exists --no-owner /tmp/defitracker-restore.dump
docker compose exec postgres rm -f /tmp/defitracker-restore.dump
docker compose up -d backend
docker compose logs --tail=100 backend
```

Перед восстановлением убедитесь, что роли проекта существуют. Не удаляйте Docker volume и не используйте `docker compose down -v`.

## 7. Справочные значения статусов и приоритетов

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT t.typname AS enum_type, e.enumlabel AS value FROM pg_type t JOIN pg_enum e ON e.enumtypid = t.oid WHERE t.typname IN ('task_status', 'task_priority') ORDER BY t.typname, e.enumsortorder;"
```

Приоритеты: `undefined`, `low`, `normal`, `high`, `critical`. Статусы задач: `planned`, `in_progress`, `reassessment`, `testing`, `successful`, `not_relevant`.


### Обновление ветки доработок

После резервного копирования примените отсутствующие миграции 027, 028 и 029 (предварительно проверьте наличие 025 и 026). Миграция 027 добавляет статус доступности, 028 — место встречи и организатора Helpdesk, 029 — право приложения отозвать историю ссылок. Существующие встречи сохраняют своего организатора, место по умолчанию не указано. Для чистой базы отдельный запуск не нужен: изменения внесены в начальную схему.
