# Перенос разработки DefiTracker на другой компьютер

Это руководство описывает, как получить актуальный код из `main`, запустить его через Docker Compose и при необходимости перенести текущую базу данных с другого компьютера.

> Текущее состояние после интеграции в `main` остаётся рабочей базой для дальнейшей разработки. Версия `2026.12.1.1` не повышается до `2026.12.1.2`: выпуск пока не объявлен, Git-тег нового выпуска не создаётся.

## 1. Что нужно перенести

Код хранится в GitHub и отдельно копировать его не нужно. Локально и безопасно переносятся только:

- файл `.env` — содержит пароли и секрет подписи токенов; не отправляйте его в GitHub и обычные чаты;
- резервная копия PostgreSQL `.dump` — если на новом компьютере нужны существующие пользователи, задачи, встречи, заметки и прочие данные.

Каталог `backups` и файл `.env` не должны попадать в Git.

## 2. Подготовка старого компьютера

Откройте PowerShell в `C:\Projects\DefiTracker`. Убедитесь, что приложение запущено, и создайте резервную копию:

```powershell
Set-Location C:\Projects\DefiTracker
New-Item -ItemType Directory -Force .\backups | Out-Null
$stamp = Get-Date -Format 'yyyyMMdd-HHmmss'
$backupName = "defitracker-transfer-$stamp.dump"

docker compose exec -T postgres pg_dump -U defitracker_admin -d defitracker -Fc -f "/tmp/$backupName"
if ($LASTEXITCODE -ne 0) { throw "Не удалось создать резервную копию PostgreSQL." }

docker compose cp "postgres:/tmp/$backupName" ".\backups\$backupName"
if ($LASTEXITCODE -ne 0) { throw "Не удалось скопировать резервную копию." }

docker compose exec postgres rm -f "/tmp/$backupName"
Get-Item ".\backups\$backupName"
```

Перенесите на новый компьютер выбранный файл из `backups` и файл `.env` через защищённый носитель или доверенное хранилище. Не удаляйте исходную копию, пока не проверите восстановление и запуск на новом компьютере.

## 3. Получение кода на новом Windows-компьютере

Установите Git for Windows и Docker Desktop с поддержкой WSL 2. Запустите Docker Desktop и дождитесь состояния Engine running.

В PowerShell:

```powershell
New-Item -ItemType Directory -Force C:\Projects | Out-Null
Set-Location C:\Projects
git clone --branch main --single-branch https://github.com/Prumyslovi/DefiTracker.git
Set-Location C:\Projects\DefiTracker

git status
git branch --show-current
git log -1 --oneline
```

Ожидаемая ветка — `main`. Проверьте, что рабочее дерево чистое.

Скопируйте перенесённый `.env` в корень `C:\Projects\DefiTracker`. Если переносите только код без данных, создайте новый файл и заполните его своими секретами:

```powershell
Copy-Item .env.example .env
notepad .env
```

Не используйте один и тот же пароль для PostgreSQL, приложения и JWT. Не публикуйте содержимое `.env`.

## 4. Вариант А — новая пустая база

Выбирайте этот вариант, если старые задачи и другие данные переносить не нужно.

```powershell
docker compose config --quiet
docker compose up -d --build
docker compose ps
docker compose run --rm --no-deps backend bootstrap-admin
```

На чистом Docker volume PostgreSQL автоматически создаёт актуальную схему из `database/init/001_schema.sql`. **Файлы из `database/migrations` вручную не запускайте:** миграции предназначены для обновления ранее созданных баз.

После запуска откройте `http://localhost:3000` и войдите под учётной записью администратора из `.env`.

## 5. Вариант Б — перенести текущую базу со старого компьютера

Выбирайте этот вариант, если нужны существующие пользователи, задачи, встречи, заметки и история.

1. Скопируйте файл резервной копии в `C:\Projects\DefiTracker\backups`.
2. Скопируйте актуальный `.env` со старого компьютера в корень проекта. В нём должны совпадать значения паролей ролей PostgreSQL с настройками, использованными при инициализации нового Docker volume. Секрет JWT также желательно сохранить прежним, чтобы не менять конфигурацию авторизации.
3. Убедитесь, что новый Docker volume ещё не содержит нужных данных. Следующие команды удаляют базу `defitracker` на этом компьютере и восстанавливают её из указанного дампа.

Запустите только PostgreSQL:

```powershell
docker compose up -d postgres
docker compose ps postgres
docker compose exec postgres pg_isready -U defitracker_admin -d defitracker
```

Укажите точное имя перенесённого файла и восстановите базу. Команды ниже предназначены только для нового компьютера, где база создаётся из переносимого дампа:

```powershell
$backupFile = ".\backups\ИМЯ-ПЕРЕНЕСЁННОГО-ФАЙЛА.dump"
if (-not (Test-Path $backupFile)) { throw "Файл резервной копии не найден: $backupFile" }

docker compose exec postgres psql -U defitracker_admin -d postgres -c "DROP DATABASE IF EXISTS defitracker WITH (FORCE);"
if ($LASTEXITCODE -ne 0) { throw "Не удалось удалить пустую базу на новом компьютере." }

docker compose exec postgres createdb -U defitracker_admin -O defitracker_admin defitracker
if ($LASTEXITCODE -ne 0) { throw "Не удалось создать базу для восстановления." }

docker compose cp $backupFile postgres:/tmp/defitracker-transfer.dump
if ($LASTEXITCODE -ne 0) { throw "Не удалось передать дамп в контейнер." }

docker compose exec postgres pg_restore -v -U defitracker_admin -d defitracker --no-owner /tmp/defitracker-transfer.dump
if ($LASTEXITCODE -ne 0) { throw "Восстановление завершилось с ошибкой. Не запускайте backend, сначала проверьте журналы PostgreSQL." }

docker compose exec postgres rm -f /tmp/defitracker-transfer.dump
```

Затем соберите и запустите приложение:

```powershell
docker compose up -d --build backend frontend
docker compose ps
Invoke-WebRequest http://localhost:8080/health/ready
```

Если восстановление прошло успешно, откройте `http://localhost:3000`.

### Нужно ли повторно применять миграции после переноса?

Если дамп снят с текущей рабочей базы проекта, миграции уже отражены в нём. В актуальном окружении миграции 014 и 016–024 применены, а изменения 012, 013 и 015 уже присутствуют в схеме. **Не запускайте их повторно после восстановления дампа.**

Если дамп сделан со значительно более старой базы, сначала остановите backend, создайте отдельную резервную копию и сверьте фактическую схему с [руководством по администрированию БД](DATABASE_ADMINISTRATION.md). Не запускайте весь каталог миграций вслепую: миграции не следует повторять, а часть из них проверяет сохранность уже существующих вложений.

## 6. Проверка и повседневная работа

Проверить контейнеры и готовность backend:

```powershell
docker compose ps
Invoke-WebRequest http://localhost:8080/health/live
Invoke-WebRequest http://localhost:8080/health/ready
docker compose logs --since=10m --tail=200
```

Получить последующие изменения из GitHub:

```powershell
Set-Location C:\Projects\DefiTracker
git switch main
git pull --ff-only origin main
docker compose up -d --build
docker compose ps
```

Обычная остановка без удаления данных:

```powershell
docker compose down
```

**Не используйте `docker compose down -v`** — команда удаляет постоянный том PostgreSQL. Не удаляйте `defitracker_postgres_data`.

## 7. Что не переносится через Git

- `.env` и секреты;
- база PostgreSQL и Docker volume;
- резервные копии из `backups`;
- локальные настройки Docker Desktop.

Код, миграции, начальная схема, Compose-конфигурация и документация находятся в GitHub. Резервную копию базы и `.env` переносите отдельно.
