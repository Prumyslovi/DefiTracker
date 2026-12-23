# Установка DefiTracker на Windows 10

Инструкция для чистого компьютера с Windows 10, Git и Docker Desktop. Все команды выполняются в PowerShell.

## 1. Подготовить компьютер

1. Установить Git for Windows.
2. Установить Docker Desktop с поддержкой WSL 2.
3. Перезагрузить компьютер, запустить Docker Desktop и дождаться состояния Engine running.
4. Проверить:

```powershell
git --version
docker --version
docker compose version
docker info
```

Если `docker info` не работает, сначала запустить Docker Desktop и дождаться полной загрузки.

## 2. Скачать нужную ветку

```powershell
New-Item -ItemType Directory -Force C:\Projects | Out-Null
Set-Location C:\Projects
git clone --branch main --single-branch https://github.com/Prumyslovi/DefiTracker.git
Set-Location C:\Projects\DefiTracker
git status
git branch --show-current
git log -1 --oneline
```

Должна быть выбрана ветка `main`, содержащая стабильный выпуск. Для обновления используйте `git pull --ff-only origin main`.

## 3. Настроить секреты

```powershell
Copy-Item .env.example .env
notepad .env
```

В файле `.env` заменить все шаблонные значения:
- POSTGRES_ADMIN_PASSWORD — пароль администратора PostgreSQL;
- APP_DB_PASSWORD — отдельный пароль приложения к PostgreSQL;
- JWT_SECRET — случайный секрет не короче 64 символов;
- BOOTSTRAP_ADMIN_EMAIL — логин первого администратора;
- BOOTSTRAP_ADMIN_PASSWORD — временный пароль администратора;
- BOOTSTRAP_ADMIN_FIRST_NAME и BOOTSTRAP_ADMIN_LAST_NAME — имя и фамилия администратора.

Не использовать примеры из шаблона как реальные пароли. Не отправлять файл `.env` в Telegram и не добавлять его в Git.

Если на компьютере заняты стандартные порты, задайте в `.env` другие значения `POSTGRES_PORT`, `BACKEND_PORT` и/или `FRONTEND_PORT`. Например, `FRONTEND_PORT=13000` изменит адрес веб-интерфейса на `http://localhost:13000`; внутренние порты контейнеров не меняются.

Проверить конфигурацию:

```powershell
docker compose config
```

## 4. Собрать и запустить

```powershell
docker compose up -d --build
docker compose ps
docker compose logs --tail=100
```

Создать первого администратора:

```powershell
docker compose run --rm --no-deps backend bootstrap-admin
```

Открыть в браузере:

```
http://localhost:3000
```

Если приложение устанавливается на компьютер, к которому будут обращаться другие сотрудники, открыть на нём `http://IP-АДРЕС-КОМПЬЮТЕРА:3000`. Разрешить входящие подключения TCP/3000 в брандмауэре Windows только из нужной локальной сети. Порты 5433 и 8080 наружу не открывать.

## 5. Проверка контейнеров и журналов

Показать состояние:

```powershell
docker compose ps
docker compose ps -a
```

Последние 200 строк всех журналов:

```powershell
docker compose logs --tail=200
```

Журналы конкретного контейнера:

```powershell
docker compose logs --tail=200 backend
docker compose logs --tail=200 frontend
docker compose logs --tail=200 postgres
```

Следить за журналом в реальном времени (остановить Ctrl+C):

```powershell
docker compose logs -f backend
docker compose logs -f postgres
```

Перезапустить только backend:

```powershell
docker compose restart backend
```

Пересобрать приложение после обновления кода:

```powershell
git pull --ff-only
docker compose up -d --build
docker compose ps
docker compose logs --tail=100 backend
```

## 6. Обновление существующей базы Helpdesk

Если база уже существовала до миграции 012, сначала сделайте резервную копию (раздел ниже), затем выполните:

```powershell
docker compose stop backend
Get-Content .\database\migrations\012_helpdesk_status_normalization.sql -Raw | docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker
docker compose up -d backend
docker compose logs --tail=100 backend
```

Миграция приводит старые статусы `unclarified`, `submitted` и `created` к `new`, задаёт корректное значение по умолчанию и индексирует фильтрацию по статусу. Она идемпотентна.

## 7. Резервная копия базы

Создать SQL-дамп:

```powershell
New-Item -ItemType Directory -Force .\backups | Out-Null
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
docker compose exec -T postgres pg_dump -U defitracker_admin -d defitracker > ".\backups\defitracker-$stamp.sql"
```

Восстановление выполнять только после остановки backend и осознанного выбора нужного дампа. Не удалять Docker volume с базой при обычном обновлении.

## 8. Администрирование тестовой базы

Создание отдельной тестовой базы, её полная очистка с сохранением ENUM-значений статусов и приоритетов, применение миграций и загрузка демонстрационных данных описаны в [руководстве по администрированию БД](DATABASE_ADMINISTRATION.md). Не выполняйте команды очистки на рабочей базе.

## 9. Важные команды

Остановить контейнеры, сохранив базу:

```powershell
docker compose stop
```

Запустить существующие контейнеры:

```powershell
docker compose start
```

Остановить и удалить контейнеры/сеть, но сохранить именованный том PostgreSQL:

```powershell
docker compose down
```

**Никогда не использовать `docker compose down -v` для обычного обновления** — ключ `-v` удаляет том с базой данных.

## Примечание по миграциям

При чистой установке PostgreSQL выполняет SQL из `database/init` автоматически при первом создании пустого тома. Для уже существующей базы init-скрипты повторно не запускаются. Перед обновлением существующей базы обязательно сделать дамп и применять только те миграции из `database/migrations`, которые ещё не применялись. Не запускать миграции повторно вслепую.
