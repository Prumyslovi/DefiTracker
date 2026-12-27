# Установка DefiTracker на Windows

Полное руководство по первичному развёртыванию на чистом компьютере Windows 10/11. Предполагается, что на машине ещё нет проекта, PostgreSQL и настроенной базы данных.

## 1. Что будет установлено

DefiTracker запускается в Docker Compose и состоит из трёх контейнеров:

- `postgres` — PostgreSQL 17 и начальная схема базы данных;
- `backend` — сервер Go;
- `frontend` — веб-интерфейс.

**Отдельно устанавливать PostgreSQL в Windows не требуется.** Он устанавливается и запускается внутри Docker-контейнера. На компьютере нужны Git и Docker Desktop.

## 2. Подготовка Windows

1. Установите Git for Windows: https://git-scm.com/download/win
2. Установите Docker Desktop: https://www.docker.com/products/docker-desktop/
3. При установке Docker Desktop включите использование WSL 2.
4. Если установщик попросит перезагрузку — перезагрузите компьютер.
5. Запустите Docker Desktop и дождитесь состояния Engine running.

Откройте PowerShell и проверьте инструменты:

```powershell
git --version
docker --version
docker compose version
docker info
```

Если `docker info` сообщает об ошибке подключения, Docker Desktop ещё не запущен или не завершил загрузку.

## 3. Получение проекта из GitHub

Команды выполняются в PowerShell:

```powershell
New-Item -ItemType Directory -Force C:\Projects | Out-Null
Set-Location C:\Projects
git clone --branch main --single-branch https://github.com/Prumyslovi/DefiTracker.git
Set-Location C:\Projects\DefiTracker
```

Проверьте, что получена стабильная ветка:

```powershell
git status
git branch --show-current
git log -1 --oneline
```

Ожидаемая ветка — `main`. Не используйте для рабочей установки экспериментальные feature-ветки.

## 4. Настройка параметров и паролей

Создайте локальный файл конфигурации:

```powershell
Copy-Item .env.example .env
notepad .env
```

Замените все шаблонные значения:

| Параметр | Назначение |
|---|---|
| `POSTGRES_ADMIN_PASSWORD` | Пароль административной роли PostgreSQL |
| `APP_DB_PASSWORD` | Отдельный пароль роли приложения |
| `DB_NAME` | Рабочая база, по умолчанию `defitracker` |
| `JWT_SECRET` | Случайный секрет для подписи токенов, не менее 64 символов |
| `BOOTSTRAP_ADMIN_EMAIL` | Логин первого администратора |
| `BOOTSTRAP_ADMIN_PASSWORD` | Временный пароль первого администратора |
| `BOOTSTRAP_ADMIN_FIRST_NAME` | Имя первого администратора |
| `BOOTSTRAP_ADMIN_LAST_NAME` | Фамилия первого администратора |

Для каждого секрета используйте отдельное случайное значение. Не копируйте пароли из примеров и не отправляйте файл `.env` посторонним. Файл уже исключён из Git.

Порты по умолчанию:

- веб-интерфейс — TCP 3000;
- backend API — TCP 8080, опубликован только на localhost;
- PostgreSQL — TCP 5433, опубликован только на localhost.

Если порт 3000 занят, измените `FRONTEND_PORT` в `.env`, например на `13000`. Для рабочей машины с доступом сотрудников укажите стабильный локальный IP компьютера в настройках сети.

Проверьте конфигурацию:

```powershell
docker compose config
```

Если команда сообщает об отсутствующих переменных или некорректной конфигурации, исправьте `.env` до запуска.

## 5. Создание рабочей базы данных с нуля

На чистой установке база создаётся автоматически при первом запуске контейнера PostgreSQL:

1. Docker создаёт базу `defitracker`.
2. Инициализационный скрипт `database/init/001_schema.sql` создаёт роль приложения `defitracker_app`, расширение, таблицы, индексы, типы и права.
3. Начальная схема уже содержит актуальную структуру приложения.

Запустите сборку и все сервисы:

```powershell
docker compose up -d --build
docker compose ps
```

Дождитесь состояния `healthy` у PostgreSQL и работающих контейнеров backend/frontend. Инициализационные SQL-файлы выполняются только при первом создании пустого тома PostgreSQL.

**Для новой базы не нужно вручную выполнять все файлы из `database/migrations`.** Они предназначены для последовательного обновления уже существующих баз. На чистой установке используется актуальная `database/init/001_schema.sql`.

Создайте первого администратора:

```powershell
docker compose run --rm --no-deps backend bootstrap-admin
```

После успешного выполнения откройте веб-интерфейс и войдите под учётной записью из `.env`:

```text
http://localhost:3000
```

Для доступа с других компьютеров локальной сети используйте адрес:

```text
http://IP-АДРЕС-КОМПЬЮТЕРА:3000
```

Разрешайте входящие подключения к TCP 3000 только из доверенной локальной сети. Не открывайте порты PostgreSQL 5433 и backend 8080 для сотрудников или Интернета.

Пример правила брандмауэра Windows, PowerShell от имени администратора:

```powershell
New-NetFirewallRule -DisplayName "DefiTracker — локальная сеть" -Direction Inbound -Protocol TCP -LocalPort 3000 -RemoteAddress LocalSubnet -Action Allow
```

## 6. Проверка после запуска

Состояние сервисов:

```powershell
docker compose ps
docker compose ps -a
```

Проверка backend:

```powershell
Invoke-WebRequest http://localhost:8080/health/live
Invoke-WebRequest http://localhost:8080/health/ready
```

Первый адрес проверяет, что сервер запущен. Второй дополнительно проверяет подключение к базе данных. Ожидаемый успешный ответ — HTTP 200.

Проверка PostgreSQL:

```powershell
docker compose exec postgres pg_isready -U defitracker_admin -d defitracker
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT current_database(), current_user;"
```

## 7. Просмотр журналов

Последние 200 строк всех сервисов:

```powershell
docker compose logs --tail=200
```

Журналы по отдельным сервисам:

```powershell
docker compose logs --tail=200 backend
docker compose logs --tail=200 frontend
docker compose logs --tail=200 postgres
```

Наблюдение в реальном времени. Для выхода нажмите Ctrl+C — контейнеры продолжат работу:

```powershell
docker compose logs -f backend
docker compose logs -f postgres
docker compose logs -f frontend
```

Показать записи за последние 15 минут:

```powershell
docker compose logs --since=15m --tail=500
```

Проверить перезапуски и состояние контейнеров:

```powershell
docker compose ps -a
docker inspect defitracker-backend --format '{{.State.Status}} | перезапуски: {{.RestartCount}}'
docker inspect defitracker-postgres --format '{{.State.Status}} | перезапуски: {{.RestartCount}}'
```

## 8. Управление сервисами

Перезапуск всех сервисов:

```powershell
docker compose restart
```

Перезапуск только backend:

```powershell
docker compose restart backend
```

Остановка приложения с сохранением данных:

```powershell
docker compose down
```

Повторный запуск:

```powershell
docker compose up -d
```

Обновление кода из стабильной ветки:

```powershell
git switch main
git pull --ff-only origin main
docker compose up -d --build
docker compose ps
docker compose logs --since=5m --tail=200
```

Перед обновлением рабочей установки сначала создайте резервную копию базы данных. Не удаляйте том PostgreSQL.

## 9. Резервное копирование и восстановление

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

Убедитесь, что файл появился:

```powershell
Get-ChildItem .\backups
```

Восстановление из выбранной копии. Это заменит содержимое целевой базы, поэтому сначала убедитесь, что указана именно нужная база:

```powershell
docker compose stop backend
docker compose cp ".\backups\ИМЯ-КОПИИ.dump" postgres:/tmp/defitracker-restore.dump
docker compose exec postgres pg_restore -U defitracker_admin -d defitracker --clean --if-exists --no-owner /tmp/defitracker-restore.dump
docker compose exec postgres rm -f /tmp/defitracker-restore.dump
docker compose up -d backend
docker compose logs --tail=100 backend
```

Храните копии отдельно от компьютера с приложением. Периодически проверяйте восстановление на отдельном экземпляре PostgreSQL, не создавая дополнительную базу в текущем окружении приложения. Копия, которую ни разу не проверяли восстановлением, не гарантирует возможность восстановления.

Для ручного создания пустой базы в PostgreSQL используется команда:

```sql
CREATE DATABASE <имя_базы> OWNER defitracker_admin;
```

Например, команда для создания рабочей базы при ручной настройке PostgreSQL:

```sql
CREATE DATABASE defitracker OWNER defitracker_admin;
```

В стандартной установке DefiTracker эту команду вручную выполнять не нужно: Docker создаёт базу `defitracker` при первом запуске пустого тома и сразу применяет начальную схему. Пример приведён для отдельной ручной установки PostgreSQL; не выполняйте его, если база уже создана.

## 10. Текущая локальная база

Для текущей разработки используется одна база PostgreSQL — `defitracker`, содержащая тестовые данные. Не создавайте `defitracker_test`, не переключайте `DB_NAME` и не переносите данные в отдельную базу. Новые миграции применяются непосредственно к существующей `defitracker`.

Перед проверкой убедитесь, что backend подключён именно к ней:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT current_database(), current_user;"
```

Если результат отличается от `defitracker`, остановитесь и проверьте корневой `.env`. Подробный порядок резервного копирования и миграций приведён в [руководстве по администрированию баз данных](DATABASE_ADMINISTRATION.md).

## 11. Полезные команды PostgreSQL

Общий шаблон просмотра строк таблицы:

```sql
SELECT * FROM имя_таблицы;
```

Например, посмотреть пользователей:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT * FROM users;"
```

Посмотреть список баз:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\l"
```

Посмотреть таблицы текущей базы:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\dt"
```

Посмотреть структуру конкретной таблицы:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\d+ tasks"
```

Посмотреть пользователей PostgreSQL и их роли:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\du"
```

Проверить, к какой базе и под какой ролью выполнено подключение:

```powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT current_database(), current_user, version();"
```

В проекте используются роли `defitracker_admin` (администрирование) и `defitracker_app` (подключение приложения). Роль `defitracker` не создаётся.

## 12. Тестовый набор данных

В репозитории есть необязательный файл `database/seeds/sample_data.sql`. Он вручную добавляет демонстрационных пользователей, задачи и серии повторяющихся задач в текущую локальную базу `defitracker`. Используйте его только при работе с тестовыми данными; не запускайте в рабочей базе.

Подробные правила миграций, очистки тестовых данных и администрирования PostgreSQL собраны в [руководстве по администрированию баз данных](DATABASE_ADMINISTRATION.md).

## 13. Важные предупреждения

- Не выполняйте `docker compose down -v` при обычной остановке или обновлении: параметр `-v` удаляет том PostgreSQL вместе с данными.
- Не удаляйте вручную `defitracker_postgres_data`.
- Не запускайте миграции повторно без проверки состояния схемы.
- Не публикуйте порты PostgreSQL и backend во внешнюю сеть.
- Не храните `.env` и резервные копии в Git.
- Перед обновлением и восстановлением всегда проверяйте, с какой базой работает backend.
