# ДефиТрекер

Локальный командный таск-трекер: задачи, Kanban, комментарии, история изменений, повторяющиеся напоминания, уведомления, аналитика и отчёты.

## Статус разработки

- **main** — стабильная основа первой версии.
- **release/first-version** — зафиксированная ветка первой версии.
- **development** — текущая интеграционная ветка разработки.
- Рабочие изменения вносятся в feature-ветки и вливаются в development через Pull Request.

## Технологии

- Backend: Go, Gin, PostgreSQL, pgx.
- Frontend: TypeScript, React, Vite.
- Запуск: Docker Compose.

## Требования

- Windows 10/11 или Linux.
- Docker Desktop с запущенным Linux Engine (Windows) либо Docker Engine + Compose plugin (Linux).
- Git.
- VS Code (необязательно).

## Первый локальный запуск (Windows PowerShell)

Клонирование:

~~~powershell
cd C:\Projects
git clone https://github.com/Prumyslovi/DefiTracker.git
cd .\DefiTracker
~~~

Если репозиторий уже клонирован:

~~~powershell
cd C:\Projects\DefiTracker
git fetch origin
git switch development
git pull --ff-only origin development
~~~

Создайте локальный файл окружения из шаблона:

~~~powershell
Copy-Item .env.example .env
~~~

Откройте .env и задайте уникальные значения секретов, паролей PostgreSQL и JWT. Не публикуйте и не отправляйте файл .env.

Проверьте конфигурацию и запустите все три сервиса:

~~~powershell
docker compose config
docker compose up -d --build
docker compose ps
~~~

Откройте приложение: http://localhost:3000

- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- Backend liveness: http://localhost:8080/health/live
- Backend readiness + проверка PostgreSQL: http://localhost:8080/health/ready
- PostgreSQL доступен с хоста на 127.0.0.1:5433.

Для первого входа задайте BOOTSTRAP_ADMIN_EMAIL, BOOTSTRAP_ADMIN_PASSWORD, BOOTSTRAP_ADMIN_FIRST_NAME, BOOTSTRAP_ADMIN_LAST_NAME в .env, пересоздайте backend и выполните bootstrap-команду:

~~~powershell
docker compose up -d --force-recreate backend
docker compose exec backend /app/api bootstrap-admin
~~~

После этого войдите через форму авторизации. Bootstrap предназначен только для создания первого администратора.

## Обновление и перезапуск

Получить последние изменения текущей ветки и пересобрать приложение:

~~~powershell
git fetch origin
git pull --ff-only origin development
docker compose up -d --build
docker compose ps
~~~

Перезапустить без пересборки:

~~~powershell
docker compose restart
~~~

Пересобрать только backend:

~~~powershell
docker compose up -d --build backend
~~~

Пересобрать только frontend:

~~~powershell
docker compose up -d --build frontend
~~~

## Диагностика и логи

### Сводное состояние

~~~powershell
docker compose ps
docker compose config --quiet
docker compose logs --since=15m --tail=300
~~~

### Логи по отдельным компонентам

~~~powershell
docker compose logs -f --since=10m backend
docker compose logs -f --since=10m postgres
docker compose logs -f --since=10m frontend
~~~

Остановить поток логов: Ctrl+C. Это не останавливает контейнеры.\n\nЕсли русские сообщения в PowerShell отображаются как кракозябры, перед просмотром логов переключите кодовую страницу: `chcp 65001`.

Backend пишет HTTP-метод, путь, статус, длительность и request ID. Ошибки серверной части содержат request ID. Для ошибок аналитики backend дополнительно пишет контекст операции и исходную ошибку PostgreSQL/SQL в журнал контейнера. В ответ API возвращается безопасное общее сообщение и request ID; детали SQL не раскрываются клиенту.

Frontend пишет сетевые и HTTP-ошибки в консоль браузера с методом, путём, HTTP-статусом и request ID. Тела запросов, пароли и токены в диагностический журнал не записываются.

Чтобы выгрузить последние frontend-логи:
1. Откройте приложение и нажмите F12.
2. Перейдите во вкладку Console.
3. Выполните downloadDefiTrackerLogs().
4. Браузер скачает JSON-файл defitracker-frontend-logs-*.json.

Чтобы посмотреть журнал в консоли: getDefiTrackerLogs().

### Как найти причину ошибки API

1. В DevTools → Network откройте упавший запрос и скопируйте значение заголовка X-Request-ID.
2. В PowerShell выполните:

~~~powershell
docker compose logs --since=30m backend | Select-String "REQUEST_ID"
~~~

3. Для ошибок подключения или запросов к PostgreSQL дополнительно проверьте:

~~~powershell
docker compose logs --since=30m postgres
~~~

4. Если контейнер завершился или перезапускается:

~~~powershell
docker compose ps -a
docker compose logs --tail=300 backend postgres
~~~

Не публикуйте логи без проверки: в них могут встречаться адреса электронной почты, идентификаторы пользователей и другие рабочие данные. Секреты и токены в логах приложения не должны присутствовать.

## Миграция БД для приоритета «Не определено»

Для существующей базы данных (если Docker volume уже создан) один раз примените миграцию перед обновлением backend:

~~~powershell
Get-Content .\database\migrations\003_task_priority_unspecified.sql | docker compose exec -T postgres psql -U defitracker_admin -d defitracker
~~~

Проверить наличие значения:

~~~powershell
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT enumlabel FROM pg_enum WHERE enumtypid = 'task_priority'::regtype ORDER BY enumsortorder;"
~~~

Для новой базы значение уже входит в database/init/001_schema.sql; отдельная команда не нужна.

## Небольшой набор тестовых данных

Тестовые записи не создаются автоматически и не загружаются при старте приложения. После создания первого пользователя/администратора их можно добавить вручную:

~~~powershell
Get-Content .\\database\\seeds\\sample_data.sql | docker compose exec -T postgres psql -U defitracker_admin -d defitracker
~~~

Скрипт добавляет до 7 обычных задач и 2 серии напоминаний, назначая их первому активному пользователю. Повторный запуск не дублирует записи. В названиях используется префикс `DEMO ·`. Это тестовые данные в вашей локальной БД, а не отдельная демо-среда. Не запускайте скрипт на рабочей базе.

## Обновление схемы БД

Для существующей базы данных применяйте новые миграции после уже выполненных миграций, в порядке номеров:

~~~powershell
Get-Content .\\database\\migrations\\003_task_priority_unspecified.sql | docker compose exec -T postgres psql -U defitracker_admin -d defitracker
Get-Content .\\database\\migrations\\004_recurring_series_management.sql | docker compose exec -T postgres psql -U defitracker_admin -d defitracker
~~~

Если миграция `003` уже применялась, повторно её запускать не нужно. Для новой базы обе структуры включены в `database/init/001_schema.sql`.

## Работа с ветками

Обновить локальную ветку разработки:

~~~powershell
git switch development
git pull --ff-only origin development
~~~

После завершения отдельной feature-работы создаётся Pull Request в development. После проверки интеграционная ветка вливается в main отдельным Pull Request. Не вливайте незавершённые изменения напрямую в main.

Пример обновления локального main после принятого релиза:

~~~powershell
git switch main
git pull --ff-only origin main
~~~

## Данные и безопасность

- PostgreSQL хранит данные в Docker volume defitracker_postgres_data.
- Для обычного перезапуска используйте docker compose down или docker compose restart.
- **Не используйте docker compose down -v**, если не хотите безвозвратно удалить локальную базу данных.
- .env содержит секреты и не должен попадать в Git.
- Не отправляйте access/refresh tokens, пароли и полные дампы БД в issues или чаты.

## Проверки

Для каждой публикации в development и main запускаются GitHub Actions:

- Backend CI: PostgreSQL integration tests, race detector, go vet, сборка API и проверка Docker Compose.
- Frontend CI: TypeScript typecheck и production build.

Результаты доступны во вкладке Actions репозитория GitHub. Локальный запуск production-сборки frontend:

~~~powershell
cd frontend
npm ci
npm run typecheck
npm run build
~~~
