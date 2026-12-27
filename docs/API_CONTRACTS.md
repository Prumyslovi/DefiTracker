# DefiTracker API contract (v1)

All application routes are prefixed with /api/v1. Authenticated routes require a Bearer access token. Dates use YYYY-MM-DD; timestamps are RFC 3339. JSON errors currently use the envelope {"error":"..."}.

## Authentication

| Method | Route | Purpose | Access |
|---|---|---|---|
| POST | /auth/login/session | Start short-lived login challenge | Public |
| POST | /auth/login | Complete challenge and issue tokens | Public |
| POST | /auth/refresh | Rotate refresh token | Refresh token |
| POST | /auth/logout | Revoke current refresh session | Refresh token |
| POST | /auth/logout-all | Revoke all sessions | Authenticated |
| GET | /auth/me | Current account | Authenticated |

## Users

| Method | Route | Purpose | Access |
|---|---|---|---|
| GET | /users/me | Current user profile | Authenticated |
| PATCH | /users/me/profile | Update own profile | Authenticated |
| PATCH | /users/me/password | Change own password | Authenticated |
| GET | /users/directory | Minimal active-team directory | Authenticated |
| GET | /users | Search/paginate accounts | Admin |
| POST | /users | Create account | Admin |
| GET | /users/:id | Read user | Authenticated |
| PATCH | /users/:id/profile | Update user profile | Admin / self |
| PATCH | /users/:id/access | Change role or active state | Admin |
| PATCH | /users/:id/password | Reset password and revoke sessions | Admin |

## Tasks

| Method | Route | Purpose | Access |
|---|---|---|---|
| GET | /tasks | List/search/filter tasks | Authenticated team member |
| POST | /tasks | Create task; admins may include multiple helpdesk_request_ids | Authenticated team member |
| GET | /tasks/:id | Read task | Authenticated team member |
| PATCH | /tasks/:id | Edit task fields/assignees; admins may add multiple helpdesk requests | Creator or admin |
| GET | /tasks/:id/helpdesk-requests | List Helpdesk requests linked to task | Admin |
| POST | /tasks/:id/status | Perform validated status transition | Assigned user or admin |
| POST | /tasks/:id/archive | Archive | Creator or admin |
| POST | /tasks/:id/unarchive | Restore from archive | Creator or admin |
| GET | /tasks/:id/history | System event history | Authenticated team member |
| GET | /tasks/:id/comments | Comments | Authenticated team member |
| POST | /tasks/:id/comments | Add comment | Authenticated team member |
| PATCH | /tasks/comments/:comment_id | Edit own comment or admin edit | Author or admin |

List query parameters:
- limit (1–100), cursor (opaque keyset cursor)
- status, priority, type (allowlisted enum values)
- search (full-text search, max 200 chars)
- assigned_to, created_by (UUID)
- created_from, created_to (inclusive Moscow calendar dates)
- overdue_only (true|false)
- include_archived (true|false)

All active team members can read all active tasks, comments and task history. The archive is queried separately. Ordinary users can edit tasks they created, change status only on tasks assigned to them, and comment on any task. Admins can edit, transition and archive any task.

## Recurring tasks

| Method | Route | Purpose | Access |
|---|---|---|---|
| GET | /recurring | List recurring series | Authenticated |
| POST | /recurring | Create series, including reminder_days_before (0–30) | Authenticated |
| PATCH | /recurring/:id | Update series definition, assignees and reminder lead time | Creator/responsible user or admin |
| PATCH | /recurring/:id/status | Activate/pause/stop series | Responsible user or admin |
| GET | /recurring/:id/comments | List comments attached to the series | Series member or admin |
| POST | /recurring/:id/comments | Add a comment to the series | Series member or admin |
| GET | /recurring/:id/occurrences | List generated periods | Authenticated |
| PATCH | /recurring/occurrences/:occurrence_id/continuation | Continue or skip a completed period | Responsible user or admin |

Series reminder lead time is a calendar-day offset (0–30). Standard tasks retain the one-day default. Series comments are separate from comments on generated occurrence tasks. Updating the series is transactional and writes an immutable event/version record.

## Заявки Helpdesk

Административные маршруты требуют роль администратора. Публичные маршруты используют персональный токен заявителя и не требуют учётной записи в приложении.

| Метод | Маршрут | Назначение | Доступ |
|---|---|---|---|
| GET | /helpdesk/requests | Список заявок и счётчики статусов | Администратор |
| POST | /helpdesk/requests | Зарегистрировать заявку от имени сотрудника | Администратор |
| GET | /helpdesk/requests/:id | Получить заявку, задачи и вложения | Администратор |
| GET | /helpdesk/submitters | Список заявителей | Администратор |
| POST | /helpdesk/submitters | Создать заявителя и персональную ссылку | Администратор |
| POST | /helpdesk/submitters/:id/link | Перевыпустить персональную ссылку | Администратор |
| PATCH | /helpdesk/requests/:id/details | Изменить описание, влияние и примечание разработчику | Администратор |
| PATCH | /helpdesk/requests/:id/status | Изменить статус с проверкой допустимого перехода | Администратор |
| POST | /helpdesk/requests/:id/tasks | Связать заявку с задачей | Администратор |
| DELETE | /helpdesk/requests/:id/tasks/:task_id | Удалить связь заявки с задачей | Администратор |
| GET | /helpdesk/requests/:id/events | История обработки заявки | Администратор |
| POST | /helpdesk/requests/:id/attachments | Добавить вложение к заявке | Администратор |
| GET | /helpdesk/requests/:id/attachments/:attachment_id | Открыть или скачать вложение | Администратор |
| DELETE | /helpdesk/requests/:id/attachments/:attachment_id | Удалить вложение | Администратор |
| GET | /helpdesk/form/:token | Данные заявителя для публичной формы | Персональная ссылка |
| GET | /helpdesk/form/:token/requests | Заявки заявителя с перечнем вложений | Персональная ссылка |
| POST | /helpdesk/form/:token/requests | Отправить заявку | Персональная ссылка |
| POST | /helpdesk/form/:token/requests/:id/attachments | Добавить вложение | Персональная ссылка |
| GET | /helpdesk/form/:token/requests/:id/attachments/:attachment_id | Открыть или скачать своё вложение | Персональная ссылка |
| DELETE | /helpdesk/form/:token/requests/:id/attachments/:attachment_id | Удалить своё вложение | Персональная ссылка |
| GET | /helpdesk/form/:token/notifications | Уведомления заявителя | Персональная ссылка |

Новая заявка получает статус «Не уточнена». Из него разрешён только переход в «На рассмотрении»: сначала руководитель уточняет сведения и фиксирует описание для разработчика. Из статуса «На рассмотрении» заявку можно принять, отклонить с обязательной причиной или отложить до выбранной даты. Заявитель получает уведомления об изменениях.

Заявки и задачи связаны отношением «многие ко многим». Заявка автоматически становится выполненной, когда все связанные с ней задачи успешно завершены.

Вложения хранятся в PostgreSQL вместе с метаданными и контрольной суммой. В кабинете заявителя и административной карточке можно открыть или скачать файл, удалить его и добавить новые вложения. Для публичных операций сервер проверяет токен, принадлежность заявки заявителю и принадлежность файла заявке.

## Notifications

| Method | Route | Purpose | Access |
|---|---|---|---|
| GET | /notifications | List own notifications | Authenticated |
| PATCH | /notifications/:id/read | Mark one as read | Owner |
| PATCH | /notifications/read-all | Mark all as read | Authenticated |

## Analytics

GET /analytics/dashboard?from=YYYY-MM-DD&to=YYYY-MM-DD&assigned_to=UUID

Returns current open/overdue counts, created task count and completed cycle count for the selected period, average completed-cycle duration, status and priority distributions, daily trend and employee load. By default it aggregates the active team. assigned_to scopes the dashboard to tasks assigned to one team member. Dates are interpreted as Moscow calendar days; the selected period is capped at 366 days. Non-admin users only see tasks they created or are assigned to.

## Reports: current support and remaining work

Task reports are generated from GET /tasks using server-side filters and keyset pagination. The report UI currently supports task tables, date ranges, status, priority, assignee and overdue filters. It does not send SQL fragments or accept user-defined query expressions.

A paginated GET /reports/history endpoint is implemented with date, actor and event-type filters. Results are restricted to tasks visible to the requesting user; administrators can review the full workspace. History rows for task creation and status transitions include the status name and duration in seconds until the next transition (or the current time for the active status). Export is intentionally out of scope.

## Security and query rules

- All SQL values are passed as pgx parameters. Query strings are never concatenated into SQL.
- Status, priority and type are validated against fixed allowlists; IDs are UUID-validated.
- Date ranges, limits, cursors and booleans are validated before repository access.
- The report builder can select only declared filters; it cannot submit SQL, table names, column names or arbitrary expressions.
- Authorization is enforced in middleware/application/repository layers; hiding a UI control is not an authorization boundary.
- React renders task/user content as text; no dangerouslySetInnerHTML is used.
- There is no LLM/prompt execution feature in this application, so prompt-injection handling is not applicable to current workflows.
- Reverse proxy is same-origin and sets security headers/CSP. Gin trusts no forwarded proxies by default; only the configured proxy layer should rewrite client IP headers.


## Notes and inline references

Task descriptions may contain `[[note:<uuid>|<title>]]` tokens. The UI inserts them from the owner's note list and renders them as links opening the corresponding floating note window. This is an inline reference, not a relational task-note association. Note access remains owner-scoped.

Note bodies support `[[task:<uuid>|<title>]]`, `[[person:<uuid>|<name>]]` and `[[request:<uuid>|<title>]]`. The editor can create these references from text triggers `д.задачи`, `д.сотрудники` and `д.заявки` by selecting an autocomplete result.

Helpdesk request/task relationships are many-to-many. The pair `(request_id, task_id)` is unique; neither side is individually unique. PATCH /tasks/:id accepts `add_helpdesk_request_ids` with multiple UUIDs.


## Встречи и приглашения

Встречи являются отдельными записями и не используют даты задач. Время начала и окончания передаётся в ISO 8601 с часовым поясом. Начало должно быть в будущем, окончание — позже начала, продолжительность — не более 24 часов. Сотрудник вне состава видит только время и состав участников. После фактического окончания встречи нельзя менять расписание или ответы; после окончания организатор может менять только итог.

Внутренние маршруты (требуют авторизации):

- `GET /api/v1/meetings` — встречи команды и сведения об участниках.
- `GET /api/v1/meetings/submitters` — активные заявители Helpdesk, которых можно пригласить.
- `POST /api/v1/meetings` — создание встречи. Тело запроса содержит `title`, `purpose`, `description`, `starts_at`, `ends_at`, массивы `internal_participant_ids`, `submitter_ids` и `external_participants`.
- `PATCH /api/v1/meetings/:id/response` — ответ внутреннего участника. Значения: `attending`, `not_attending`, `time_proposed`.
- `PATCH /api/v1/meetings/:id/proposals/:participant_type/:participant_id/accept` — принять предложение нового времени. Тип участника: `internal` или `submitter`. Действие доступно создателю встречи.
- `PATCH /api/v1/meetings/:id/outcome` — заполнить, исправить или очистить Markdown-итог после окончания встречи. Действие доступно только организатору.

Публичные маршруты кабинета заявителя используют существующий токен Helpdesk:

- `GET /api/v1/helpdesk/form/:token/meetings` — встречи конкретного заявителя и его собственные ответы.
- `PATCH /api/v1/helpdesk/form/:token/meetings/:id/response` — ответить на приглашение или предложить новое время.

В публичном ответе нет данных других участников. Заявитель Helpdesk может подтвердить участие или предложить новое время; принять предложение может только организатор. Внешние контакты, добавленные вручную в состав встречи, не получают публичной ссылки и не могут отправлять ответы или предложения переноса. После фактического окончания встречи ответы и переносы недоступны. После окончания встречи только организатор может сохранить, изменить или очистить Markdown-итог. При ротации ссылки прежние хеши сохраняются в `helpdesk_submitter_token_history`, поэтому ранее выданные ссылки продолжают работать. Подробные примеры запросов приведены в [описании встреч](MEETINGS.md).
