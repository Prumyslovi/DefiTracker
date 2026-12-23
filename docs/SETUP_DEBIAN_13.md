# Установка DefiTracker на Debian 13

Полное руководство по первичному развёртыванию на чистом сервере Debian 13. Предполагается, что на сервере ещё нет проекта, Docker, PostgreSQL и базы данных.

## 1. Состав установки

DefiTracker запускается в Docker Compose:

- `postgres` — PostgreSQL 17 и начальная схема;
- `backend` — сервер Go;
- `frontend` — веб-интерфейс.

PostgreSQL устанавливается в отдельном Docker-контейнере. Устанавливать системный пакет PostgreSQL на Debian не требуется. На сервер устанавливаются Docker Engine, Compose plugin и Git.

Рекомендуется использовать отдельный сервер или виртуальную машину с постоянным локальным IP-адресом. Перед началом убедитесь, что есть доступ к серверу с правами `sudo`.

## 2. Обновление системы и установка необходимых пакетов

Выполните:

```bash
sudo apt update
sudo apt upgrade -y
sudo apt install -y ca-certificates curl git
```

## 3. Установка Docker Engine и Compose plugin

Удалите конфликтующие пакеты, если они присутствуют:

```bash
sudo apt remove -y docker.io docker-doc docker-compose podman-docker containerd runc
```

Добавьте официальный репозиторий Docker:

```bash
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc
```

```bash
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/debian $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
```

Установите Docker и необходимые плагины:

```bash
sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
sudo systemctl enable --now docker
```

Проверьте установку:

```bash
sudo docker --version
sudo docker compose version
sudo docker info
```

Для дальнейших команд ниже используется `sudo docker`, чтобы не менять права доступа к сокету Docker. Добавление пользователя в группу `docker` фактически предоставляет ему права уровня root, поэтому делайте это только осознанно.

## 4. Получение проекта из GitHub

Создайте каталог и получите стабильную ветку:

```bash
sudo mkdir -p /opt/defitracker
sudo chown "$USER":"$USER" /opt/defitracker
git clone --branch main --single-branch https://github.com/Prumyslovi/DefiTracker.git /opt/defitracker
cd /opt/defitracker
```

Проверьте состояние:

```bash
git status
git branch --show-current
git log -1 --oneline
```

Для рабочей установки должна использоваться ветка `main`, а не экспериментальная ветка разработки.

## 5. Настройка конфигурации и секретов

Создайте локальный файл настроек:

```bash
cp .env.example .env
chmod 600 .env
nano .env
```

Замените шаблонные значения:

| Параметр | Назначение |
|---|---|
| `POSTGRES_ADMIN_PASSWORD` | Пароль административной роли PostgreSQL |
| `APP_DB_PASSWORD` | Отдельный пароль роли приложения |
| `DB_NAME` | Имя рабочей базы, по умолчанию `defitracker` |
| `JWT_SECRET` | Случайный секрет для подписи токенов, не менее 64 символов |
| `BOOTSTRAP_ADMIN_EMAIL` | Логин первого администратора |
| `BOOTSTRAP_ADMIN_PASSWORD` | Временный пароль первого администратора |
| `BOOTSTRAP_ADMIN_FIRST_NAME` | Имя первого администратора |
| `BOOTSTRAP_ADMIN_LAST_NAME` | Фамилия первого администратора |

Для генерации случайного секрета можно использовать:

```bash
openssl rand -base64 48
```

Сгенерируйте отдельные значения для паролей PostgreSQL и JWT. Не используйте один секрет в нескольких параметрах.

Порты по умолчанию: веб-интерфейс TCP 3000, backend TCP 8080 (только localhost сервера), PostgreSQL TCP 5433 (только localhost сервера). Для изменения портов отредактируйте `.env`.

Проверьте конфигурацию:

```bash
sudo docker compose config
```

## 6. Создание рабочей базы данных с нуля

При первом запуске Docker Compose создаёт PostgreSQL 17, базу `defitracker` и применяет начальный файл `database/init/001_schema.sql`. Скрипт создаёт роль приложения `defitracker_app`, расширение, таблицы, индексы, типы и необходимые права.

Запустите сервисы:

```bash
sudo docker compose up -d --build
sudo docker compose ps
```

Дождитесь, пока PostgreSQL станет `healthy`, а остальные контейнеры — работающими.

**Не применяйте вручную все файлы из `database/migrations` к новой базе.** Они предназначены для обновления ранее созданных баз. Актуальная чистая схема уже находится в `database/init/001_schema.sql`.

Создайте первого администратора:

```bash
sudo docker compose run --rm --no-deps backend bootstrap-admin
```

Откройте интерфейс с рабочего компьютера в локальной сети:

```text
http://IP-АДРЕС-СЕРВЕРА:3000
```

## 7. Сетевой доступ и защита

Порты PostgreSQL и backend в Compose привязаны к localhost сервера. Для сотрудников публикуется только веб-интерфейс на TCP 3000.

Если используется UFW, разрешите доступ к веб-интерфейсу только из корпоративной сети. Например, для сети `192.168.7.0/24`:

```bash
sudo ufw allow from 192.168.7.0/24 to any port 3000 proto tcp
sudo ufw status verbose
```

Замените пример сети на фактическую подсеть организации. Не открывайте TCP 5433 и 8080. Учитывайте, что опубликованные Docker-порты могут обходить обычные правила UFW; для строгой фильтрации настройте правила на уровне nftables/сетевого экрана и проверьте доступ с другой машины.

Если сервер доступен из Интернета, не публикуйте веб-интерфейс напрямую без HTTPS и дополнительной сетевой защиты. Для внешнего доступа используйте обратный прокси с TLS и ограничьте доступ к административным интерфейсам.

## 8. Проверка после запуска

Состояние контейнеров:

```bash
sudo docker compose ps
sudo docker compose ps -a
```

Проверка backend:

```bash
curl -i http://127.0.0.1:8080/health/live
curl -i http://127.0.0.1:8080/health/ready
```

Первый адрес проверяет запуск сервера, второй — доступность базы данных. Ожидаемый ответ — HTTP 200.

Проверка PostgreSQL:

```bash
sudo docker compose exec postgres pg_isready -U defitracker_admin -d defitracker
sudo docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT current_database(), current_user;"
```

## 9. Журналы и диагностика

Последние 200 строк всех сервисов:

```bash
sudo docker compose logs --tail=200
```

Журналы отдельных компонентов:

```bash
sudo docker compose logs --tail=200 backend
sudo docker compose logs --tail=200 frontend
sudo docker compose logs --tail=200 postgres
```

Наблюдение в реальном времени:

```bash
sudo docker compose logs -f backend
```

Выход из просмотра — Ctrl+C. Контейнеры продолжат работу.

Журналы за последние 15 минут:

```bash
sudo docker compose logs --since=15m --tail=500
```

Состояние и число перезапусков контейнера:

```bash
sudo docker compose ps -a
sudo docker inspect defitracker-backend --format '{{.State.Status}} | перезапуски: {{.RestartCount}}'
sudo docker inspect defitracker-postgres --format '{{.State.Status}} | перезапуски: {{.RestartCount}}'
```

Системный журнал Docker:

```bash
sudo journalctl -u docker --since "1 hour ago" --no-pager
sudo journalctl -u docker -f
```

## 10. Управление сервисами и обновление

Перезапуск всех сервисов:

```bash
sudo docker compose restart
```

Перезапуск backend:

```bash
sudo docker compose restart backend
```

Остановка с сохранением данных:

```bash
sudo docker compose down
```

Повторный запуск:

```bash
sudo docker compose up -d
```

Обновление стабильной версии:

```bash
cd /opt/defitracker
git switch main
git pull --ff-only origin main
sudo docker compose up -d --build
sudo docker compose ps
sudo docker compose logs --since=5m --tail=200
```

Перед обновлением рабочей базы создайте резервную копию. Не удаляйте том PostgreSQL.

## 11. Резервное копирование и восстановление

Создайте каталог копий вне каталога репозитория:

```bash
sudo mkdir -p /var/backups/defitracker
sudo chown "$USER":"$USER" /var/backups/defitracker
chmod 700 /var/backups/defitracker
```

Создайте полную резервную копию в формате PostgreSQL:

```bash
STAMP=$(date +%Y%m%d-%H%M%S)
sudo docker compose exec -T postgres pg_dump -U defitracker_admin -d defitracker -Fc -f /tmp/defitracker-backup.dump
sudo docker compose cp postgres:/tmp/defitracker-backup.dump "/var/backups/defitracker/defitracker-$STAMP.dump"
sudo docker compose exec postgres rm -f /tmp/defitracker-backup.dump
```

Проверьте, что файл создан:

```bash
ls -lh /var/backups/defitracker
```

Восстановление выбранной копии полностью заменяет содержимое базы. Остановите backend и проверьте имя файла перед выполнением:

```bash
sudo docker compose stop backend
sudo docker compose cp /var/backups/defitracker/ИМЯ-КОПИИ.dump postgres:/tmp/defitracker-restore.dump
sudo docker compose exec postgres pg_restore -U defitracker_admin -d defitracker --clean --if-exists --no-owner /tmp/defitracker-restore.dump
sudo docker compose exec postgres rm -f /tmp/defitracker-restore.dump
sudo docker compose up -d backend
sudo docker compose logs --tail=100 backend
```

Храните резервные копии на отдельном носителе или другом сервере. Регулярно проверяйте восстановление на отдельной тестовой базе.

Для ручного создания пустой базы в PostgreSQL используется команда:

```sql
CREATE DATABASE <имя_базы> OWNER defitracker_admin;
```

Например, команда для создания рабочей базы при ручной настройке PostgreSQL:

```sql
CREATE DATABASE defitracker OWNER defitracker_admin;
```

В стандартной установке DefiTracker эту команду вручную выполнять не нужно: Docker создаёт базу `defitracker` при первом запуске пустого тома и сразу применяет начальную схему. Пример приведён для отдельной ручной установки PostgreSQL; не выполняйте его, если база уже создана.

## 12. Отдельная тестовая база

Создавайте тестовую базу отдельно от рабочей. Сначала сохраните структуру текущей рабочей базы, затем создайте тестовую:

```bash
sudo docker compose exec -T postgres pg_dump -U defitracker_admin -d defitracker --schema-only --no-owner -f /tmp/defitracker-schema.sql
sudo docker compose exec postgres createdb -U defitracker_admin -O defitracker_admin defitracker_test
sudo docker compose exec postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker_test -f /tmp/defitracker-schema.sql
```

Выдайте приложению необходимые права:

```bash
sudo docker compose exec postgres psql -v ON_ERROR_STOP=1 -U defitracker_admin -d defitracker_test -c "GRANT CONNECT ON DATABASE defitracker_test TO defitracker_app; GRANT USAGE ON SCHEMA public TO defitracker_app; GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO defitracker_app; GRANT USAGE, SELECT, UPDATE ON ALL SEQUENCES IN SCHEMA public TO defitracker_app; ALTER DEFAULT PRIVILEGES FOR ROLE defitracker_admin IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO defitracker_app; ALTER DEFAULT PRIVILEGES FOR ROLE defitracker_admin IN SCHEMA public GRANT USAGE, SELECT, UPDATE ON SEQUENCES TO defitracker_app;"
```

Чтобы backend подключался к тестовой базе, измените в корневом `.env`:

```env
DB_NAME=defitracker_test
```

Пересоздайте backend:

```bash
sudo docker compose up -d --force-recreate backend
sudo docker compose logs --tail=100 backend
```

Для возврата к рабочей базе установите `DB_NAME=defitracker` и повторите команду пересоздания backend. Всегда проверяйте текущую базу перед тестированием:

```bash
sudo docker compose exec postgres psql -U defitracker_admin -d defitracker_test -c "SELECT current_database();"
```

Удалить только тестовую базу:

```bash
sudo docker compose stop backend
sudo docker compose exec postgres dropdb -U defitracker_admin --if-exists defitracker_test
```

После этого верните `DB_NAME=defitracker` и запустите backend.

## 13. Полезные команды PostgreSQL

Общий шаблон запроса для просмотра строк:

```sql
SELECT * FROM имя_таблицы;
```

Пример для таблицы задач:

```bash
sudo docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT * FROM tasks;"
```

Список баз данных:

```bash
sudo docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\l"
```

Список таблиц:

```bash
sudo docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\dt"
```

Структура таблицы:

```bash
sudo docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\d+ tasks"
```

Роли PostgreSQL:

```bash
sudo docker compose exec postgres psql -U defitracker_admin -d defitracker -c "\\du"
```

Текущая база, пользователь и версия PostgreSQL:

```bash
sudo docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT current_database(), current_user, version();"
```

Роли проекта: `defitracker_admin` — администрирование, `defitracker_app` — подключение приложения. Роль `defitracker` не создаётся.

## 14. Тестовые данные и дополнительные руководства

Необязательный файл `database/seeds/sample_data.sql` предназначен только для отдельной тестовой базы. Не запускайте его в рабочей базе.

Дополнительные инструкции по применению миграций, очистке тестовой базы и администрированию PostgreSQL: [руководство по администрированию баз данных](DATABASE_ADMINISTRATION.md).

## 15. Важные предупреждения

- Не выполняйте `sudo docker compose down -v`: эта команда удаляет постоянный том PostgreSQL вместе с данными.
- Не удаляйте том `defitracker_postgres_data`.
- Не запускайте миграции повторно без проверки состояния схемы.
- Не публикуйте PostgreSQL и backend во внешнюю сеть.
- Не храните `.env` и резервные копии в Git.
- Перед восстановлением или тестированием убедитесь, что выбрана правильная база.
