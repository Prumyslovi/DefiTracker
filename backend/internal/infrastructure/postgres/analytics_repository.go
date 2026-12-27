package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	analyticsapp "defitracker/internal/application/analytics"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AnalyticsRepository struct{pool *pgxpool.Pool}
func NewAnalyticsRepository(pool *pgxpool.Pool)*AnalyticsRepository{return &AnalyticsRepository{pool:pool}}

func(r *AnalyticsRepository)Dashboard(ctx context.Context,assignedTo string,from,to time.Time)(*analyticsapp.Dashboard,error){
	// Даты в фильтре трактуются как московские календарные дни, а не как UTC.
	const query=`
		WITH visible_tasks AS (
			SELECT t.id,t.status::text AS status,t.priority::text AS priority,t.created_at,
				c.planned_due_date
			FROM tasks t
			LEFT JOIN task_cycles c ON c.task_id=t.id AND c.is_current=TRUE
			WHERE t.archived_at IS NULL
			AND t.type = 'standard'
			AND ($1::uuid IS NULL OR EXISTS (
				SELECT 1 FROM task_assignees selected WHERE selected.task_id=t.id AND selected.user_id=$1
			))
		)
		SELECT
			COUNT(*) FILTER (WHERE status NOT IN ('successful','not_relevant')),
			COUNT(*) FILTER (WHERE status NOT IN ('successful','not_relevant')
				AND planned_due_date<(NOW() AT TIME ZONE 'Europe/Moscow')::date),
			COUNT(*) FILTER (WHERE created_at >= ($2::date::timestamp AT TIME ZONE 'Europe/Moscow') AND created_at < (($3::date + 1)::timestamp AT TIME ZONE 'Europe/Moscow')),
			COALESCE((
				SELECT COUNT(*)
				FROM task_status_history h
				JOIN visible_tasks v ON v.id=h.task_id
				WHERE h.new_status='successful'
					AND h.created_at >= ($2::date::timestamp AT TIME ZONE 'Europe/Moscow') AND h.created_at < (($3::date + 1)::timestamp AT TIME ZONE 'Europe/Moscow')
			),0),
			COALESCE((
				SELECT AVG(EXTRACT(EPOCH FROM (c.completed_at-c.started_at))/3600.0)
				FROM task_cycles c
				JOIN visible_tasks v ON v.id=c.task_id
				WHERE c.started_at IS NOT NULL AND c.completed_at IS NOT NULL
					AND c.completed_at >= ($2::date::timestamp AT TIME ZONE 'Europe/Moscow') AND c.completed_at < (($3::date + 1)::timestamp AT TIME ZONE 'Europe/Moscow')
			),0),
			COALESCE((
				SELECT jsonb_object_agg(x.status,x.amount)
				FROM (SELECT status,COUNT(*) AS amount FROM visible_tasks GROUP BY status) x
			),'{}'::jsonb),
			COALESCE((
				SELECT jsonb_object_agg(x.priority,x.amount)
				FROM (SELECT priority,COUNT(*) AS amount FROM visible_tasks GROUP BY priority) x
			),'{}'::jsonb),
			COALESCE((
				SELECT jsonb_agg(jsonb_build_object(
					'date', d.day::date::text,
					'created', COALESCE(c.created,0),
					'completed', COALESCE(x.completed,0)
				) ORDER BY d.day)
				FROM generate_series(
					CASE WHEN ($3::date-$2::date)>180 THEN date_trunc('month',$2::date)::date ELSE $2::date END,
					CASE WHEN ($3::date-$2::date)>180 THEN date_trunc('month',$3::date)::date ELSE $3::date END,
					CASE WHEN ($3::date-$2::date)>180 THEN INTERVAL '1 month' ELSE INTERVAL '1 day' END
				) AS d(day)
				LEFT JOIN (
					SELECT CASE WHEN ($3::date-$2::date)>180 THEN date_trunc('month',created_at AT TIME ZONE 'Europe/Moscow')::date ELSE (created_at AT TIME ZONE 'Europe/Moscow')::date END AS day,COUNT(*) AS created
					FROM visible_tasks
					WHERE (created_at AT TIME ZONE 'Europe/Moscow')::date BETWEEN $2::date AND $3::date
					GROUP BY 1
				) c ON c.day=d.day::date
				LEFT JOIN (
					SELECT CASE WHEN ($3::date-$2::date)>180 THEN date_trunc('month',h.created_at AT TIME ZONE 'Europe/Moscow')::date ELSE (h.created_at AT TIME ZONE 'Europe/Moscow')::date END AS day,COUNT(*) AS completed
					FROM task_status_history h JOIN visible_tasks v ON v.id=h.task_id
					WHERE h.new_status='successful'
						AND (h.created_at AT TIME ZONE 'Europe/Moscow')::date BETWEEN $2::date AND $3::date
					GROUP BY 1
				) x ON x.day=d.day::date
			),'[]'::jsonb),
			COALESCE((
				SELECT jsonb_agg(jsonb_build_object(
					'user_id',u.id::text,'first_name',u.first_name,'last_name',u.last_name,
					'open_tasks',COALESCE(x.open_tasks,0),'overdue_tasks',COALESCE(x.overdue_tasks,0),
					'tasks_by_status',COALESCE(x.tasks_by_status,'{}'::jsonb),
					'meetings_by_response',COALESCE(mt.meetings_by_response,'{}'::jsonb),
					'meetings_by_status',COALESCE(mt.meetings_by_status,'{}'::jsonb),
					'meetings_count',COALESCE(mt.meetings_count,0),
					'meetings_minutes',COALESCE(mt.meetings_minutes,0)
				) ORDER BY u.last_name,u.first_name)
				FROM users u
				LEFT JOIN (
					SELECT a.user_id,
						COUNT(DISTINCT v.id) FILTER (WHERE v.status NOT IN ('successful','not_relevant')) AS open_tasks,
						COUNT(DISTINCT v.id) FILTER (WHERE v.status NOT IN ('successful','not_relevant')
							AND v.planned_due_date<(NOW() AT TIME ZONE 'Europe/Moscow')::date) AS overdue_tasks,
						jsonb_build_object(
							'planned',COUNT(DISTINCT v.id) FILTER (WHERE v.status='planned'),
							'in_progress',COUNT(DISTINCT v.id) FILTER (WHERE v.status='in_progress'),
							'reassessment',COUNT(DISTINCT v.id) FILTER (WHERE v.status='reassessment'),
							'testing',COUNT(DISTINCT v.id) FILTER (WHERE v.status='testing'),
							'successful',COUNT(DISTINCT v.id) FILTER (WHERE v.status='successful'),
							'not_relevant',COUNT(DISTINCT v.id) FILTER (WHERE v.status='not_relevant')
						) AS tasks_by_status
					FROM task_assignees a JOIN visible_tasks v ON v.id=a.task_id GROUP BY a.user_id
				) x ON x.user_id=u.id
				LEFT JOIN (
					SELECT p.user_id,
					COUNT(*) FILTER (WHERE m.status='scheduled' AND p.response<>'not_attending') AS meetings_count,
					COALESCE(SUM(EXTRACT(EPOCH FROM (m.ends_at-m.starts_at))/60.0) FILTER (WHERE m.status='scheduled' AND p.response<>'not_attending'),0) AS meetings_minutes,
					jsonb_build_object('scheduled',COUNT(*) FILTER (WHERE m.status='scheduled'),'cancelled',COUNT(*) FILTER (WHERE m.status='cancelled')) AS meetings_by_status,
					jsonb_build_object(
						'pending',COUNT(*) FILTER (WHERE m.status='scheduled' AND p.response='pending'),
						'attending',COUNT(*) FILTER (WHERE m.status='scheduled' AND p.response='attending'),
						'not_attending',COUNT(*) FILTER (WHERE m.status='scheduled' AND p.response='not_attending'),
						'time_proposed',COUNT(*) FILTER (WHERE m.status='scheduled' AND p.response='time_proposed')
					) AS meetings_by_response
					FROM meeting_internal_participants p JOIN meetings m ON m.id=p.meeting_id
					WHERE (m.starts_at AT TIME ZONE 'Europe/Moscow')::date BETWEEN $2::date AND $3::date
					GROUP BY p.user_id
				) mt ON mt.user_id=u.id
				WHERE u.is_active=TRUE AND ($1::uuid IS NULL OR u.id=$1)
			),'[]'::jsonb)
		FROM visible_tasks
	`
	result:=&analyticsapp.Dashboard{From:from,To:to,ByStatus:map[string]int64{},ByPriority:map[string]int64{},Trend:[]analyticsapp.TrendPoint{},EmployeeLoad:[]analyticsapp.EmployeeLoad{}}
	var statuses,priorities,trend,employeeLoad []byte
	err:=r.pool.QueryRow(ctx,query,nullableUUID(assignedTo),from.Format("2006-01-02"),to.Format("2006-01-02")).Scan(
		&result.OpenTasks,&result.OverdueTasks,&result.CreatedInPeriod,&result.CompletedInPeriod,
		&result.AverageCycleHours,&statuses,&priorities,&trend,&employeeLoad,
	)
	if err!=nil{return nil,fmt.Errorf("build analytics dashboard: %w",err)}
	if len(statuses)>0{if err:=json.Unmarshal(statuses,&result.ByStatus);err!=nil{return nil,fmt.Errorf("decode status summary: %w",err)}}
	if len(priorities)>0{if err:=json.Unmarshal(priorities,&result.ByPriority);err!=nil{return nil,fmt.Errorf("decode priority summary: %w",err)}}
	if len(trend)>0{if err:=json.Unmarshal(trend,&result.Trend);err!=nil{return nil,fmt.Errorf("decode trend: %w",err)}}
	if len(employeeLoad)>0{if err:=json.Unmarshal(employeeLoad,&result.EmployeeLoad);err!=nil{return nil,fmt.Errorf("decode employee load: %w",err)}}
	if result.AverageCycleHours<0{result.AverageCycleHours=0}
	return result,nil
}

var _ analyticsapp.Repository=(*AnalyticsRepository)(nil)
