package postgres

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	notifyapp "defitracker/internal/application/notifications"
	"defitracker/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationRepository struct{pool *pgxpool.Pool}
func NewNotificationRepository(pool *pgxpool.Pool)*NotificationRepository{return &NotificationRepository{pool:pool}}

func(r *NotificationRepository)List(ctx context.Context,userID string,filter notifyapp.Filter)(*notifyapp.Page,error){
	var cursorAt *time.Time
	var cursorID any
	if filter.Cursor!=""{
		data,err:=base64.RawURLEncoding.DecodeString(filter.Cursor)
		if err!=nil{return nil,notifyapp.ErrInvalidInput}
		parts:=strings.SplitN(string(data),"|",2)
		if len(parts)!=2||!domain.ValidUUID(parts[1]){return nil,notifyapp.ErrInvalidInput}
		parsed,err:=time.Parse(time.RFC3339Nano,parts[0])
		if err!=nil{return nil,notifyapp.ErrInvalidInput}
		cursorAt,cursorID=&parsed,parts[1]
	}
	rows,err:=r.pool.Query(ctx,`
		SELECT id::text,task_id::text,request_id::text,meeting_id::text,type::text,title,message,is_read,created_at,read_at
		FROM notifications
		WHERE user_id=$1
			AND (NOT $2::boolean OR is_read=FALSE)
			AND ($3::timestamptz IS NULL OR (created_at,id)<($3,$4::uuid))
		ORDER BY created_at DESC,id DESC
		LIMIT $5
	`,userID,filter.UnreadOnly,cursorAt,cursorID,filter.Limit+1)
	if err!=nil{return nil,fmt.Errorf("list notifications: %w",err)}
	defer rows.Close()
	items:=make([]notifyapp.Notification,0,filter.Limit+1)
	for rows.Next(){
		var item notifyapp.Notification
		if err:=rows.Scan(&item.ID,&item.TaskID,&item.RequestID,&item.MeetingID,&item.Type,&item.Title,&item.Message,&item.IsRead,&item.CreatedAt,&item.ReadAt);err!=nil{
			return nil,fmt.Errorf("scan notification: %w",err)
		}
		items=append(items,item)
	}
	if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate notifications: %w",err)}
	var unread int64
	if err:=r.pool.QueryRow(ctx,`
		SELECT COUNT(*) FROM notifications WHERE user_id=$1 AND is_read=FALSE
	`,userID).Scan(&unread);err!=nil{return nil,fmt.Errorf("count unread notifications: %w",err)}
	page:=&notifyapp.Page{Items:items,UnreadCount:unread}
	if len(items)>filter.Limit{
		page.HasMore=true
		page.Items=items[:filter.Limit]
		last:=page.Items[len(page.Items)-1]
		page.NextCursor=base64.RawURLEncoding.EncodeToString([]byte(last.CreatedAt.Format(time.RFC3339Nano)+"|"+last.ID))
	}
	if page.Items==nil{page.Items=[]notifyapp.Notification{}}
	return page,nil
}

func(r *NotificationRepository)MarkRead(ctx context.Context,userID,id string)error{
	tag,err:=r.pool.Exec(ctx,`
		UPDATE notifications
		SET is_read=TRUE,read_at=COALESCE(read_at,NOW())
		WHERE id=$1 AND user_id=$2
	`,id,userID)
	if err!=nil{return fmt.Errorf("mark notification read: %w",err)}
	if tag.RowsAffected()==0{return notifyapp.ErrNotFound}
	return nil
}

func(r *NotificationRepository)MarkAllRead(ctx context.Context,userID string)(int64,error){
	tag,err:=r.pool.Exec(ctx,`
		UPDATE notifications SET is_read=TRUE,read_at=COALESCE(read_at,NOW())
		WHERE user_id=$1 AND is_read=FALSE
	`,userID)
	if err!=nil{return 0,fmt.Errorf("mark all notifications read: %w",err)}
	return tag.RowsAffected(),nil
}

// GenerateDeadlineReminders создает по одному напоминанию на пользователя и срок задачи.
func(r *NotificationRepository)GenerateDeadlineReminders(ctx context.Context)(int64,error){
	tx,err:=r.pool.Begin(ctx)
	if err!=nil{return 0,fmt.Errorf("begin deadline reminders: %w",err)}
	defer tx.Rollback(ctx)
	var locked bool
	if err:=tx.QueryRow(ctx,` SELECT pg_try_advisory_xact_lock(804221608) `).Scan(&locked);err!=nil{
		return 0,fmt.Errorf("lock deadline reminders: %w",err)
	}
	if !locked{return 0,nil}
	tag,err:=tx.Exec(ctx,`
		WITH due_tasks AS (
			SELECT t.id,t.title,t.created_by,c.planned_due_date,
				CASE WHEN c.planned_due_date=((NOW() AT TIME ZONE 'Europe/Moscow')::date + COALESCE(s.reminder_days_before,1)) THEN 'deadline_approaching'::notification_type
					ELSE 'deadline_overdue'::notification_type END AS reminder_type
			FROM tasks t
			JOIN task_cycles c ON c.task_id=t.id AND c.is_current=TRUE
			LEFT JOIN regular_occurrences o ON o.task_id=t.id
			LEFT JOIN regular_series s ON s.id=o.series_id
			WHERE t.archived_at IS NULL
				AND t.status IN ('planned','in_progress','reassessment','testing')
				AND c.planned_due_date IS NOT NULL
				AND (c.planned_due_date=((NOW() AT TIME ZONE 'Europe/Moscow')::date + COALESCE(s.reminder_days_before,1))
					OR c.planned_due_date<(NOW() AT TIME ZONE 'Europe/Moscow')::date)
		), recipients AS (
			SELECT d.id AS task_id,d.title,d.planned_due_date,d.reminder_type,d.created_by AS user_id
			FROM due_tasks d
			UNION
			SELECT d.id,d.title,d.planned_due_date,d.reminder_type,a.user_id
			FROM due_tasks d JOIN task_assignees a ON a.task_id=d.id
		)
		INSERT INTO notifications(user_id,task_id,type,title,message)
		SELECT r.user_id,r.task_id,r.reminder_type,r.title,
			'Срок: '||to_char(r.planned_due_date,'DD.MM.YYYY')
		FROM recipients r
		WHERE NOT EXISTS (
			SELECT 1 FROM notifications n
			WHERE n.user_id=r.user_id AND n.task_id=r.task_id
				AND n.type=r.reminder_type
				AND n.message='Срок: '||to_char(r.planned_due_date,'DD.MM.YYYY')
		)
	`)
	if err!=nil{return 0,fmt.Errorf("insert deadline reminders: %w",err)}
	if err:=tx.Commit(ctx);err!=nil{return 0,fmt.Errorf("commit deadline reminders: %w",err)}
	return tag.RowsAffected(),nil
}

var _ notifyapp.Repository=(*NotificationRepository)(nil)
