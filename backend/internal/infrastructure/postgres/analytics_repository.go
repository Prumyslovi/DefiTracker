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

func(r *AnalyticsRepository)Dashboard(ctx context.Context,_ string,_ bool,assignedTo string,from,to time.Time)(*analyticsapp.Dashboard,error){
	const query=`
		WITH visible_tasks AS (
			SELECT t.id,t.status::text AS status,t.priority::text AS priority,t.created_at,
				c.planned_due_date
			FROM tasks t
			LEFT JOIN task_cycles c ON c.task_id=t.id AND c.is_current=TRUE
			WHERE t.archived_at IS NULL
			AND ($3::uuid IS NULL OR EXISTS (
				SELECT 1 FROM task_assignees a WHERE a.task_id=t.id AND a.user_id=$3
			))
		)
		SELECT
			COUNT(*) FILTER (WHERE status NOT IN ('successful','not_relevant')),
			COUNT(*) FILTER (WHERE status NOT IN ('successful','not_relevant')
				AND planned_due_date<(NOW() AT TIME ZONE 'Europe/Moscow')::date),
			COUNT(*) FILTER (WHERE created_at >= $4::date AND created_at < $5::date+1),
			COALESCE((
				SELECT COUNT(DISTINCT h.task_id)
				FROM task_status_history h
				JOIN visible_tasks v ON v.id=h.task_id
				WHERE h.new_status='successful'
					AND h.created_at >= $4::date AND h.created_at < $5::date+1
			),0),
			COALESCE((
				SELECT AVG(EXTRACT(EPOCH FROM (c.completed_at-c.started_at))/3600.0)
				FROM task_cycles c
				JOIN visible_tasks v ON v.id=c.task_id
				WHERE c.started_at IS NOT NULL AND c.completed_at IS NOT NULL
					AND c.completed_at >= $4::date AND c.completed_at < $5::date+1
			),0),
			COALESCE((
				SELECT jsonb_object_agg(x.status,x.amount)
				FROM (SELECT status,COUNT(*) AS amount FROM visible_tasks GROUP BY status) x
			),'{}'::jsonb),
			COALESCE((
				SELECT jsonb_object_agg(x.priority,x.amount)
				FROM (SELECT priority,COUNT(*) AS amount FROM visible_tasks GROUP BY priority) x
			),'{}'::jsonb)
		FROM visible_tasks
	`
	result:=&analyticsapp.Dashboard{From:from,To:to,ByStatus:map[string]int64{},ByPriority:map[string]int64{}}
	var statuses,priorities []byte
	err:=r.pool.QueryRow(ctx,query,nullableUUID(assignedTo),from.Format("2006-01-02"),to.Format("2006-01-02")).Scan(
		&result.OpenTasks,&result.OverdueTasks,&result.CreatedInPeriod,&result.CompletedInPeriod,
		&result.AverageCycleHours,&statuses,&priorities,
	)
	if err!=nil{return nil,fmt.Errorf("build analytics dashboard: %w",err)}
	if len(statuses)>0{if err:=json.Unmarshal(statuses,&result.ByStatus);err!=nil{return nil,fmt.Errorf("decode status summary: %w",err)}}
	if len(priorities)>0{if err:=json.Unmarshal(priorities,&result.ByPriority);err!=nil{return nil,fmt.Errorf("decode priority summary: %w",err)}}
	if result.AverageCycleHours<0{result.AverageCycleHours=0}
	return result,nil
}

var _ analyticsapp.Repository=(*AnalyticsRepository)(nil)
