# ДефиТрекер

Локальный командный таск-трекер для небольшой команды. Проект объединяет задачи, Kanban-доску, комментарии, историю изменений, повторяющиеся напоминания, уведомления, аналитику и отчёты.

> `main` — стабильная ветка. Актуальная интеграционная разработка ведётся в `development`. Перед использованием новых функций сверяйтесь с соответствующей веткой и её документацией.

## Технологии

- **Backend:** Go, Gin, PostgreSQL, pgx.
- **Frontend:** TypeScript, React, Vite.
- **Запуск:** Docker Compose.
- **Архитектура:** разделение domain, application, infrastructure и presentation; бизнес-правила не должны зависеть от HTTP и PostgreSQL.

## Требования

- Windows 10/11 или Linux.
- Git.
- Docker Desktop с запущенным Linux Engine (Windows) либо Docker Engine и Docker Compose plugin (Linux).
- VS Code — необязательно.

## Быстрый запуск (Windows PowerShell)

Клонируйте репозиторий:

~~~powershell
cd C:\Projects
git clone https://github.com/Prumyslovi/DefiTracker.git
cd .\DefiTracker
~~~

Создайте локальный файл окружения:

~~~powershell
Copy-Item .env.example .env
~~~

Откройте `.env` и задайте собственные пароли и секреты. Не публикуйте этот файл и не добавляйте его в Git.

Проверьте конфигурацию и запустите приложение:

~~~powershell
docker compose config
docker compose up -d --build
docker compose ps
~~~

После запуска:

- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- Liveness: http://localhost:8080/health/live
- Readiness (включая проверку PostgreSQL): http://localhost:8080/health/ready
- PostgreSQL с хоста: 127.0.0.1:5433

### Первый администратор

Укажите в `.env` параметры `BOOTSTRAP_ADMIN_EMAIL`, `BOOTSTRAP_ADMIN_PASSWORD`, `BOOTSTRAP_ADMIN_FIRST_NAME`, `BOOTSTRAP_ADMIN_LAST_NAME`, затем выполните:

~~~powershell
docker compose up -d --force-recreate backend
docker compose exec backend /app/api bootstrap-admin
~~~

Bootstrap-команда предназначена для создания первого администратора. После успешного создания войдите через интерфейс приложения.

## Обновление приложения

Для получения стабильной версии:

~~~powershell
git fetch origin
git switch main
git pull --ff-only origin main
docker compose up -d --build
docker compose ps
~~~

Для тестирования текущей интеграционной разработки переключитесь на `development`:

~~~powershell
git fetch origin
git switch development
git pull --ff-only origin development
docker compose up -d --build
~~~

Не переключайтесь на feature-ветки для обычного использования, если специально не проверяете незавершённые изменения.

## Логи и диагностика

Состояние контейнеров:

~~~powershell
docker compose ps
docker compose logs --since=15m --tail=300
~~~

Логи отдельных компонентов:

~~~powershell
docker compose logs -f --since=10m backend
docker compose logs -f --since=10m frontend
docker compose logs -f --since=10m postgres
~~~

Остановить просмотр логов можно через Ctrl+C — контейнеры продолжат работать.

Проверка API:

~~~powershell
Invoke-WebRequest http://localhost:8080/health/live
Invoke-WebRequest http://localhost:8080/health/ready
~~~

Для поиска ошибки запроса откройте DevTools браузера → Network, найдите неуспешный запрос и скопируйте `X-Request-ID`. Затем найдите его в backend-логах:

~~~powershell
docker compose logs --since=30m backend | Select-String "REQUEST_ID"
~~~

Не публикуйте логи без проверки: в них могут встречаться рабочие адреса электронной почты и идентификаторы пользователей.

## Разработка и проверки

- Изолируйте бизнес-правила в domain/application.
- Доступ к PostgreSQL размещайте в infrastructure; HTTP-обработчики — в presentation.
- Не переносите SQL, Gin-типы и детали транспорта в domain.
- Новые сценарии покрывайте unit- и integration-тестами.
- Изменения интегрируйте через Pull Request в `development`; стабильные проверенные изменения выпускайте через Pull Request в `main`.

Backend-тесты из каталога backend:

~~~powershell
cd backend
go test ./...
~~~

Production-сборка frontend:

~~~powershell
cd frontend
npm ci
npm run typecheck
npm run build
~~~

## Данные и безопасность

- PostgreSQL хранит данные в Docker volume.
- `.env` содержит секреты и не должен попадать в Git.
- Не передавайте access/refresh tokens, пароли и полные дампы БД в issues или чаты.
- **Не используйте `docker compose down -v`**, если не хотите удалить локальную базу данных вместе с Docker volume.

## Документация

Внутренняя документация проекта находится в каталоге `docs/`. Документы по API, архитектуре, миграциям и правилам разработки обновляются вместе с соответствующими изменениями в интеграционной ветке `development`.
