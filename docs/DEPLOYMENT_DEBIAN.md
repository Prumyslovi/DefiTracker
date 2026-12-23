# Развёртывание ДефиТрекера на Debian через Docker Compose

## Схема

- frontend — веб-интерфейс и встроенный Nginx, порт 3000 хоста.
- backend — API, доступен веб-интерфейсу внутри Docker-сети.
- postgres — база PostgreSQL в именованном томе defitracker_postgres_data.
- Для сотрудников адрес: http://АДРЕС-СЕРВЕРА:3000.

В docker-compose.yml опубликован на сетевые интерфейсы только порт веб-интерфейса. Порты API и PostgreSQL привязаны к 127.0.0.1 хоста. Между контейнерами используется внутренняя сеть Docker.

## Установка Docker Engine и Compose plugin

Команды ниже предназначены для Debian 12/13 и устанавливают Docker из официального apt-репозитория Docker. Выполняйте их от пользователя с правами sudo.

```bash
sudo apt update
sudo apt install -y ca-certificates curl
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc

echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/debian \
  $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | \
  sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
sudo systemctl enable --now docker
sudo docker run hello-world
docker compose version
```

Далее используйте `sudo docker` и `sudo docker compose`, если текущему пользователю не выданы права на Docker daemon. Членство в группе `docker` фактически предоставляет root-уровень доступа к серверу; добавляйте туда только доверенных администраторов.

## Требования

- Debian 12/13 x64.
- Установленные Docker Engine и Docker Compose Plugin.
- Доступ сотрудников к серверу по локальной сети.
- Открытый на межсетевом экране только TCP-порт 3000 для нужной подсети.

## Переменные окружения

Скопируйте шаблон `.env.example` в `.env` в корне проекта и замените все значения секретов. Если стандартные порты заняты, измените `POSTGRES_PORT` (5433), `BACKEND_PORT` (8080) и/или `FRONTEND_PORT` (3000); меняются только host-порты, внутренняя сеть Docker остаётся прежней. Минимально нужны:

```bash
cp .env.example .env
openssl rand -base64 48
```

Сгенерируйте отдельное значение для каждого секрета. Вставьте их в `.env`, не используйте один секрет для разных назначений.

```dotenv
POSTGRES_ADMIN_PASSWORD=длинный-случайный-пароль
APP_DB_PASSWORD=другой-длинный-случайный-пароль
JWT_SECRET=случайная-строка-достаточной-длины
BOOTSTRAP_ADMIN_EMAIL=admin@example.local
BOOTSTRAP_ADMIN_PASSWORD=пароль-администратора
BOOTSTRAP_ADMIN_FIRST_NAME=Администратор
BOOTSTRAP_ADMIN_LAST_NAME=Системы
```

Создавайте секреты генератором случайных значений, не используйте приведённые примеры буквально. Ограничьте доступ к файлу:

```bash
chmod 600 .env
```

Файл .env не должен попадать в Git, резервные копии исходного кода или общедоступные каталоги.

## Первый запуск

Клонируйте репозиторий и перейдите на интеграционную ветку, если тестируете актуальные изменения:

```bash
git clone https://github.com/Prumyslovi/DefiTracker.git
cd DefiTracker
git switch main
cp .env.example .env
chmod 600 .env
```

Перед запуском заполните секреты в `.env`. Не используйте демонстрационные значения на рабочем сервере.


```bash
docker compose config
docker compose up -d --build
docker compose run --rm --no-deps backend bootstrap-admin
docker compose ps
docker compose logs --tail=100
```

Откройте с рабочего компьютера http://АДРЕС-СЕРВЕРА:3000. Войдите под созданной учётной записью администратора. Используйте пароль, заданный в BOOTSTRAP_ADMIN_PASSWORD.

## Доступ к приложению и демонстрация

Для презентации в локальной сети откройте на рабочем компьютере `http://АДРЕС-СЕРВЕРА:3000` или внутреннее DNS-имя сервера. Ноутбук разработчика для работы приложения не нужен: Docker-контейнеры и PostgreSQL должны быть запущены на постоянно работающем сервере. После выключения ноутбука приложение останется доступно, пока сервер, сеть и контейнеры работают.

Текущая конфигурация рассчитана на локальную сеть. Для доступа через интернет сначала настройте доменное имя, HTTPS через reverse proxy, firewall, резервное копирование и отдельную проверку безопасности. Не публикуйте PostgreSQL и backend напрямую.

## Межсетевой экран

Разрешите TCP/3000 только из фактической подсети организации. Пример для UFW (замените подсеть на реальную):

```bash
sudo ufw allow from 192.168.7.0/24 to any port 3000 proto tcp
sudo ufw status
```

Не открывайте для сотрудников и тем более для интернета порты 5433 и 8080. Для доступа из локальной сети достаточно веб-порта 3000.

## Обновление

1. Создайте резервную копию базы данных.
2. Получите согласованную версию проекта.
3. Выполните docker compose up -d --build.
4. Проверьте docker compose ps, журналы и вход в приложение.

Не выполняйте docker compose down -v: ключ -v удаляет именованные тома и может привести к потере базы данных.

Если обновляется уже существующая база со старой версии, сначала сделайте резервную копию и остановите backend. Миграцию 003 можно безопасно повторить; миграцию 004 запускайте только если колонка `reminder_days_before` ещё не существует.

```bash
docker compose stop backend
docker compose cp database/migrations/003_task_priority_unspecified.sql postgres:/tmp/003.sql
docker compose exec postgres psql -U defitracker_admin -d defitracker -f /tmp/003.sql
docker compose exec postgres psql -U defitracker_admin -d defitracker -c "SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='regular_series' AND column_name='reminder_days_before') AS migration_004_applied;"
```

Если результат `false`, выполните:

```bash
docker compose cp database/migrations/004_recurring_series_management.sql postgres:/tmp/004.sql
docker compose exec postgres psql -U defitracker_admin -d defitracker -f /tmp/004.sql
```

Для версии с привязкой заявок к уведомлениям примените миграцию 009 на существующей базе. Скрипты из `database/init` выполняются PostgreSQL только при первом создании пустого тома и не обновляют уже существующий том автоматически.

```bash
docker compose stop backend
docker compose cp database/migrations/009_notification_request_reference.sql postgres:/tmp/009.sql
docker compose exec postgres psql -U defitracker_admin -d defitracker -v ON_ERROR_STOP=1 -f /tmp/009.sql
```

Для постоянного отображения персональных ссылок сотрудников примените миграцию 010. Она добавляет поле для шифротекста ссылки; существующие заявки и их вложения не изменяются. Секрет `JWT_SECRET` должен оставаться стабильным, поскольку от него выводится ключ шифрования ссылок.

```bash
docker compose cp database/migrations/010_helpdesk_encrypted_form_token.sql postgres:/tmp/010.sql
docker compose exec postgres psql -U defitracker_admin -d defitracker -v ON_ERROR_STOP=1 -f /tmp/010.sql

docker compose cp database/migrations/011_helpdesk_completion_for_deferred.sql postgres:/tmp/011.sql
docker compose exec postgres psql -U defitracker_admin -d defitracker -v ON_ERROR_STOP=1 -f /tmp/011.sql
```

Миграция 011 корректирует автоматическое завершение заявки: она закроется после успеха всех связанных задач, даже если на этот момент заявка отложена или возвращена на рассмотрение. Отказ не переопределяется.

Затем пересоберите сервисы:

```bash
docker compose up -d --build
docker compose ps
```

## Резервное копирование

Пример создания SQL-дампа:

```bash
docker exec defitracker-postgres pg_dump -U defitracker_admin defitracker > defitracker-backup-$(date +%F).sql
```

Копии следует хранить отдельно от сервера, ограничить доступ к ним и регулярно проверять восстановление на тестовом экземпляре.

## Проверки после запуска

- Контейнеры postgres, backend и frontend работают.
- Веб-интерфейс доступен с рабочего компьютера по LAN-адресу.
- Вход и обновление сессии работают.
- Создание, редактирование и просмотр задач работают.
- База сохраняет данные после перезапуска контейнеров.
- Порт веб-интерфейса доступен только из доверенной сети согласно правилам firewall.

## Важное замечание

Публичный доступ через интернет пока не является частью этого этапа. Не перенаправляйте порт 3000 на маршрутизатор и не публикуйте сервер до отдельной подготовки HTTPS, политики доступа, резервного копирования и проверки безопасности.