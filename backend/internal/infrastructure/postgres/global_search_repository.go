package postgres

import (
	"context"
	"fmt"
	"strings"

	searchapp "defitracker/internal/application/search"

	"github.com/jackc/pgx/v5/pgxpool"
)

type GlobalSearchRepository struct { pool *pgxpool.Pool }

func NewGlobalSearchRepository(pool *pgxpool.Pool) *GlobalSearchRepository {
	return &GlobalSearchRepository{pool: pool}
}

// Search ищет по задачам, комментариям, сериям, сотрудникам, уведомлениям и истории.
// Доступ к сериям и уведомлениям ограничен правами текущего пользователя.
func (r *GlobalSearchRepository) Search(ctx context.Context, actorID string, isAdmin bool, query string, limit int) ([]searchapp.Result, error) {
	// Экранируем знаки шаблона, чтобы строка пользователя искалась буквально.
	query = strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(query)
	const statement = `
		WITH matches AS (
			SELECT t.id::text AS id, 'task'::text AS type, t.title AS title,
				LEFT(t.description, 180) AS subtitle, t.id::text AS task_id, t.updated_at
			FROM tasks t
			WHERE t.title ILIKE '%' || $1 || '%' ESCAPE '\\'
				OR t.description ILIKE '%' || $1 || '%' ESCAPE '\\'

			UNION ALL

			SELECT c.id::text, 'comment'::text, LEFT(c.content, 180),
				'Комментарий к задаче: ' || t.title, t.id::text, c.updated_at
			FROM task_comments c JOIN tasks t ON t.id = c.task_id
			WHERE c.content ILIKE '%' || $1 || '%' ESCAPE '\\'

			UNION ALL

			SELECT s.id::text, 'recurring'::text, s.title, LEFT(s.description, 180),
				NULL::text, s.updated_at
			FROM regular_series s
			WHERE ($3::boolean OR s.created_by = $2 OR s.responsible_id = $2
				OR EXISTS (SELECT 1 FROM regular_series_assignees a WHERE a.series_id=s.id AND a.user_id=$2))
				AND (s.title ILIKE '%' || $1 || '%' ESCAPE '\\'
					OR s.description ILIKE '%' || $1 || '%' ESCAPE '\\')

			UNION ALL

			SELECT u.id::text, 'person'::text, u.first_name || ' ' || u.last_name,
				'Сотрудник команды', NULL::text, u.updated_at
			FROM users u
			WHERE u.is_active = TRUE
				AND (u.first_name ILIKE '%' || $1 || '%' ESCAPE '\\'
					OR u.last_name ILIKE '%' || $1 || '%' ESCAPE '\\')

			UNION ALL

			SELECT n.id::text, 'notification'::text, n.title, LEFT(n.message, 180),
				n.task_id::text, n.created_at
			FROM notifications n
			WHERE n.user_id = $2
				AND (n.title ILIKE '%' || $1 || '%' ESCAPE '\\'
					OR n.message ILIKE '%' || $1 || '%' ESCAPE '\\')

			UNION ALL

			SELECT e.id::text, 'history'::text, 'Изменение задачи: ' || t.title,
				COALESCE(NULLIF(e.reason, ''), e.event_type), t.id::text, e.created_at
			FROM task_events e JOIN tasks t ON t.id = e.task_id
			WHERE COALESCE(e.reason, '') ILIKE '%' || $1 || '%' ESCAPE '\\'
				OR COALESCE(e.old_value::text, '') ILIKE '%' || $1 || '%' ESCAPE '\\'
				OR COALESCE(e.new_value::text, '') ILIKE '%' || $1 || '%' ESCAPE '\\'
		)
		SELECT id, type, title, COALESCE(subtitle, ''), COALESCE(task_id, ''), updated_at
		FROM matches ORDER BY updated_at DESC, type, id LIMIT $4
	`
	rows, err := r.pool.Query(ctx, statement, query, actorID, isAdmin, limit)
	if err != nil { return nil, fmt.Errorf("поиск по рабочему пространству: %w", err) }
	defer rows.Close()

	result := make([]searchapp.Result, 0, limit)
	for rows.Next() {
		var item searchapp.Result
		if err := rows.Scan(&item.ID, &item.Type, &item.Title, &item.Subtitle, &item.TaskID, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("чтение результата глобального поиска: %w", err)
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("перебор результатов глобального поиска: %w", err) }
	return result, nil
}
