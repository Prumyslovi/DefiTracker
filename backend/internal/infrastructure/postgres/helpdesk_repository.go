package postgres

import(
 "context"
 "encoding/json"
 "fmt"
 "time"
 hd "defitracker/internal/application/helpdesk"
 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgxpool"
)
type HelpdeskRepository struct{pool *pgxpool.Pool}
func NewHelpdeskRepository(p *pgxpool.Pool)*HelpdeskRepository{return &HelpdeskRepository{pool:p}}
func(r *HelpdeskRepository)loadAttachments(ctx context.Context,q *hd.Request)error{rows,err:=r.pool.Query(ctx,`SELECT id::text,original_name,media_type,size_bytes FROM helpdesk_request_attachments WHERE request_id=$1 ORDER BY created_at,id`,q.ID);if err!=nil{return err};defer rows.Close();q.Attachments=make([]hd.Attachment,0);for rows.Next(){var a hd.Attachment;if err:=rows.Scan(&a.ID,&a.Name,&a.MediaType,&a.Size);err!=nil{return err};q.Attachments=append(q.Attachments,a)};return rows.Err()}
func(r *HelpdeskRepository)List(ctx context.Context)([]hd.Request,error){
 rows,err:=r.pool.Query(ctx,`SELECT q.id::text,q.submitter_id::text,s.first_name,s.last_name,s.department,q.title,q.description,COALESCE(q.comment,''),q.impact,q.status,COALESCE(q.rejection_reason,''),q.deferred_until,q.next_reminder_at,q.submitted_at,q.updated_at FROM helpdesk_requests q JOIN helpdesk_submitters s ON s.id=q.submitter_id WHERE q.status<>'completed' ORDER BY CASE q.status WHEN 'new' THEN 0 WHEN 'under_review' THEN 1 WHEN 'accepted' THEN 2 WHEN 'deferred' THEN 3 ELSE 4 END,q.submitted_at DESC`)
 if err!=nil{return nil,fmt.Errorf("list helpdesk requests: %w",err)};defer rows.Close()
 out:=make([]hd.Request,0)
 for rows.Next(){var q hd.Request;if err:=rows.Scan(&q.ID,&q.SubmitterID,&q.FirstName,&q.LastName,&q.Department,&q.Title,&q.Description,&q.DeveloperNote,&q.Impact,&q.Status,&q.RejectionReason,&q.DeferredUntil,&q.NextReminderAt,&q.SubmittedAt,&q.UpdatedAt);err!=nil{return nil,err};q.Tasks=[]hd.TaskLink{};if err:=r.loadTasks(ctx,&q);err!=nil{return nil,err};if err:=r.loadAttachments(ctx,&q);err!=nil{return nil,err};out=append(out,q)}
 return out,rows.Err()
}
func(r *HelpdeskRepository)Get(ctx context.Context,id string)(*hd.Request,error){
 var q hd.Request
 err:=r.pool.QueryRow(ctx,`SELECT q.id::text,q.submitter_id::text,s.first_name,s.last_name,s.department,q.title,q.description,COALESCE(q.comment,''),q.impact,q.status,COALESCE(q.rejection_reason,''),q.deferred_until,q.next_reminder_at,q.submitted_at,q.updated_at FROM helpdesk_requests q JOIN helpdesk_submitters s ON s.id=q.submitter_id WHERE q.id=$1`,id).Scan(&q.ID,&q.SubmitterID,&q.FirstName,&q.LastName,&q.Department,&q.Title,&q.Description,&q.DeveloperNote,&q.Impact,&q.Status,&q.RejectionReason,&q.DeferredUntil,&q.NextReminderAt,&q.SubmittedAt,&q.UpdatedAt)
 if err==pgx.ErrNoRows{return nil,hd.ErrNotFound};if err!=nil{return nil,err};q.Tasks=[]hd.TaskLink{};if err:=r.loadTasks(ctx,&q);err!=nil{return nil,err};if err:=r.loadAttachments(ctx,&q);err!=nil{return nil,err};return &q,nil
}
func(r *HelpdeskRepository)loadTasks(ctx context.Context,q *hd.Request)error{
 rows,err:=r.pool.Query(ctx,`SELECT t.id::text,t.title,t.status::text,l.linked_at FROM helpdesk_request_tasks l JOIN tasks t ON t.id=l.task_id WHERE l.request_id=$1 ORDER BY l.linked_at`,q.ID);if err!=nil{return err};defer rows.Close()
 for rows.Next(){var t hd.TaskLink;if err:=rows.Scan(&t.TaskID,&t.Title,&t.Status,&t.LinkedAt);err!=nil{return err};q.Tasks=append(q.Tasks,t)};return rows.Err()
}
func(r *HelpdeskRepository)CreateSubmitter(ctx context.Context,first,last,dept,hash string,ciphertext []byte,actor string)(*hd.Submitter,error){
 var s hd.Submitter
 err:=r.pool.QueryRow(ctx,`INSERT INTO helpdesk_submitters(first_name,last_name,department,access_token_hash,access_token_ciphertext,created_by) VALUES($1,$2,$3,$4,$5,$6) RETURNING id::text,first_name,last_name,department,is_active,created_at`,first,last,dept,hash,ciphertext,actor).Scan(&s.ID,&s.FirstName,&s.LastName,&s.Department,&s.IsActive,&s.CreatedAt)
 if err!=nil{return nil,fmt.Errorf("create helpdesk submitter: %w",err)};return &s,nil
}
func(r *HelpdeskRepository)RotateSubmitterToken(ctx context.Context,id,hash string,ciphertext []byte)error{
 tx,err:=r.pool.Begin(ctx);if err!=nil{return err};defer tx.Rollback(ctx)
 var oldHash string
 if err=tx.QueryRow(ctx,`SELECT access_token_hash FROM helpdesk_submitters WHERE id=$1 AND is_active=TRUE FOR UPDATE`,id).Scan(&oldHash);err==pgx.ErrNoRows{return hd.ErrNotFound}else if err!=nil{return err}
 if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_submitter_token_history(submitter_id,token_hash) VALUES($1,$2) ON CONFLICT DO NOTHING`,id,oldHash);err!=nil{return err}
 if _,err=tx.Exec(ctx,`UPDATE helpdesk_submitters SET access_token_hash=$2,access_token_ciphertext=$3 WHERE id=$1`,id,hash,ciphertext);err!=nil{return err}
 return tx.Commit(ctx)
}
func(r *HelpdeskRepository)ListSubmitters(ctx context.Context)([]hd.Submitter,error){
 rows,err:=r.pool.Query(ctx,`SELECT id::text,first_name,last_name,department,is_active,created_at,access_token_ciphertext FROM helpdesk_submitters ORDER BY is_active DESC,last_name,first_name`);if err!=nil{return nil,err};defer rows.Close();out:=make([]hd.Submitter,0)
 for rows.Next(){var s hd.Submitter;if err:=rows.Scan(&s.ID,&s.FirstName,&s.LastName,&s.Department,&s.IsActive,&s.CreatedAt,&s.AccessTokenCiphertext);err!=nil{return nil,err};out=append(out,s)};return out,rows.Err()
}
func(r *HelpdeskRepository)PublicSubmitter(ctx context.Context,hash string)(*hd.Submitter,error){
 var s hd.Submitter;err:=r.pool.QueryRow(ctx,`SELECT id::text,first_name,last_name,department,is_active,created_at FROM helpdesk_submitters WHERE is_active=TRUE AND (access_token_hash=$1 OR EXISTS(SELECT 1 FROM helpdesk_submitter_token_history h WHERE h.submitter_id=helpdesk_submitters.id AND h.token_hash=$1))`,hash).Scan(&s.ID,&s.FirstName,&s.LastName,&s.Department,&s.IsActive,&s.CreatedAt)
 if err==pgx.ErrNoRows{return nil,hd.ErrNotFound};if err!=nil{return nil,err};return &s,nil
}
func(r *HelpdeskRepository)CreateOnBehalf(ctx context.Context,submitterID,actor string,in hd.SubmitInput)(*hd.Request,error){
 tx,err:=r.pool.Begin(ctx);if err!=nil{return nil,err};defer tx.Rollback(ctx)
 var active bool
 if err:=tx.QueryRow(ctx,`SELECT is_active FROM helpdesk_submitters WHERE id=$1 FOR SHARE`,submitterID).Scan(&active);err==pgx.ErrNoRows{return nil,hd.ErrNotFound}else if err!=nil{return nil,err}
 if !active{return nil,hd.ErrConflict}
 var id string
 err=tx.QueryRow(ctx,`INSERT INTO helpdesk_requests(submitter_id,title,description,impact,comment) VALUES($1,$2,$3,$4,'') RETURNING id::text`,submitterID,in.Title,in.Description,in.Impact).Scan(&id);if err!=nil{return nil,err}
 if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_request_events(request_id,actor_id,event_type,new_value) VALUES($1,$2,'submitted_by_admin',jsonb_build_object('status','new','source','admin'))`,id,actor);err!=nil{return nil,err}
 if _,err=tx.Exec(ctx,`INSERT INTO notifications(user_id,request_id,type,title,message) SELECT id,$2,'helpdesk_submitted','Новая заявка',$1 FROM users WHERE role='admin' AND is_active=TRUE`,in.Title,id);err!=nil{return nil,err}
 if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_submitter_notifications(submitter_id,request_id,title,message) VALUES($1,$2,'Заявка зарегистрирована','Руководитель зарегистрировал заявку от вашего имени.')`,submitterID,id);err!=nil{return nil,err}
 if err=tx.Commit(ctx);err!=nil{return nil,err};return r.Get(ctx,id)
}
func(r *HelpdeskRepository)Submit(ctx context.Context,hash string,in hd.SubmitInput)(*hd.Request,error){
 tx,err:=r.pool.Begin(ctx);if err!=nil{return nil,err};defer tx.Rollback(ctx)
 var sid string;if err:=tx.QueryRow(ctx,`SELECT id::text FROM helpdesk_submitters WHERE is_active=TRUE AND (access_token_hash=$1 OR EXISTS(SELECT 1 FROM helpdesk_submitter_token_history h WHERE h.submitter_id=helpdesk_submitters.id AND h.token_hash=$1)) FOR SHARE`,hash).Scan(&sid);err==pgx.ErrNoRows{return nil,hd.ErrNotFound}else if err!=nil{return nil,err}
 var id string
 err=tx.QueryRow(ctx,`INSERT INTO helpdesk_requests(submitter_id,title,description,impact,comment) VALUES($1,$2,$3,$4,'') RETURNING id::text`,sid,in.Title,in.Description,in.Impact).Scan(&id);if err!=nil{return nil,err}
 if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_request_events(request_id,event_type,new_value) VALUES($1,'submitted',jsonb_build_object('status','new'))`,id);err!=nil{return nil,err}
 if _,err=tx.Exec(ctx,`INSERT INTO notifications(user_id,request_id,type,title,message) SELECT id,$2,'helpdesk_submitted','Новая заявка',$1 FROM users WHERE role='admin' AND is_active=TRUE`,in.Title,id);err!=nil{return nil,err}
 if err=tx.Commit(ctx);err!=nil{return nil,err};return r.Get(ctx,id)
}
func(r *HelpdeskRepository)UpdateDetails(ctx context.Context,id,actor string,in hd.DetailsInput)(*hd.Request,error){
 tx,err:=r.pool.Begin(ctx);if err!=nil{return nil,err};defer tx.Rollback(ctx)
 var old map[string]any=make(map[string]any)
 err=tx.QueryRow(ctx,`SELECT jsonb_build_object('title',title,'description',description,'developer_note',COALESCE(comment,''),'impact',impact) FROM helpdesk_requests WHERE id=$1 AND status IN ('new','under_review') FOR UPDATE`,id).Scan(&old)
 if err==pgx.ErrNoRows{return nil,hd.ErrNotFound};if err!=nil{return nil,err}
 next:=map[string]any{"title":in.Title,"description":in.Description,"developer_note":in.DeveloperNote,"impact":in.Impact}
 oldJSON,_:=json.Marshal(old);newJSON,_:=json.Marshal(next)
 _,err=tx.Exec(ctx,`UPDATE helpdesk_requests SET title=$2,description=$3,comment=$4,impact=$5,updated_at=NOW() WHERE id=$1`,id,in.Title,in.Description,in.DeveloperNote,in.Impact);if err!=nil{return nil,err}
 _,err=tx.Exec(ctx,`INSERT INTO helpdesk_request_events(request_id,actor_id,event_type,old_value,new_value) VALUES($1,$2,'details_updated',$3::jsonb,$4::jsonb)`,id,actor,oldJSON,newJSON);if err!=nil{return nil,err}
 if err=tx.Commit(ctx);err!=nil{return nil,err};return r.Get(ctx,id)
}
func(r *HelpdeskRepository)UpdateStatus(ctx context.Context,id,actor string,in hd.StatusInput)(*hd.Request,error){
 tx,err:=r.pool.Begin(ctx);if err!=nil{return nil,err};defer tx.Rollback(ctx)
 var old string;var submitter string
 err=tx.QueryRow(ctx,`SELECT status,submitter_id::text FROM helpdesk_requests WHERE id=$1 FOR UPDATE`,id).Scan(&old,&submitter);if err==pgx.ErrNoRows{return nil,hd.ErrNotFound};if err!=nil{return nil,err}
 allowed:=map[string]bool{"new":in.Status=="under_review","under_review":in.Status=="accepted"||in.Status=="rejected"||in.Status=="deferred","deferred":in.Status=="under_review"||in.Status=="rejected"||in.Status=="accepted","accepted":in.Status=="deferred"||in.Status=="under_review"}
 if !allowed[old]{return nil,hd.ErrConflict}
 var deferred any;var reminder any
 if in.Status=="deferred"{deferred=in.DeferredUntil;reminder=in.DeferredUntil}
 _,err=tx.Exec(ctx,`UPDATE helpdesk_requests SET status=$2::varchar,rejection_reason=CASE WHEN $2::varchar='rejected' THEN $3 ELSE NULL END,deferred_until=$4,next_reminder_at=$5,reviewed_by=$6,accepted_by=CASE WHEN $2::varchar='accepted' THEN $6 ELSE accepted_by END,updated_at=NOW() WHERE id=$1`,id,in.Status,in.Reason,deferred,reminder,actor);if err!=nil{return nil,err}
 oldJSON,_:=json.Marshal(map[string]string{"status":old});newJSON,_:=json.Marshal(map[string]string{"status":in.Status})
 if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_request_events(request_id,actor_id,event_type,old_value,new_value,reason) VALUES($1,$2,'status_changed',$3::jsonb,$4::jsonb,NULLIF($5,''))`,id,actor,oldJSON,newJSON,in.Reason);err!=nil{return nil,err}
 title:="Обновление заявки";message:="Статус заявки изменён."
 switch in.Status{case "accepted":title="Заявка принята";message="Заявка принята в работу.";case "rejected":title="Заявка отклонена";message="Причина: "+in.Reason;case "deferred":title="Заявка отложена";message="Повторное рассмотрение: "+in.DeferredUntil.Format(time.RFC3339);case "under_review":title="Заявка на рассмотрении";message="Заявка возвращена на рассмотрение."}
 if in.Status=="accepted"{
  var linked,pending int
  if err=tx.QueryRow(ctx,`SELECT COUNT(*) FROM helpdesk_request_tasks WHERE request_id=$1`,id).Scan(&linked);err!=nil{return nil,err}
  if linked>0 {
   if err=tx.QueryRow(ctx,`SELECT COUNT(*) FROM helpdesk_request_tasks l JOIN tasks t ON t.id=l.task_id WHERE l.request_id=$1 AND t.status<>'successful'`,id).Scan(&pending);err!=nil{return nil,err}
  }
  if linked>0&&pending==0{
   if _,err=tx.Exec(ctx,`UPDATE helpdesk_requests SET status='completed',completed_at=NOW(),updated_at=NOW() WHERE id=$1`,id);err!=nil{return nil,err}
   if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_request_events(request_id,event_type,old_value,new_value) VALUES($1,'completed_automatically','{"status":"accepted"}'::jsonb,'{"status":"completed"}'::jsonb)`,id);err!=nil{return nil,err}
   title="Заявка выполнена";message="Все связанные задачи уже успешно завершены."
  }
 }
 if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_submitter_notifications(submitter_id,request_id,title,message) VALUES($1,$2,$3,$4)`,submitter,id,title,message);err!=nil{return nil,err}
 if err=tx.Commit(ctx);err!=nil{return nil,err};return r.Get(ctx,id)
}
func(r *HelpdeskRepository)LinkTask(ctx context.Context,id,task,actor string)(*hd.Request,error){
 tx,err:=r.pool.Begin(ctx);if err!=nil{return nil,err};defer tx.Rollback(ctx)
 var status string;if err:=tx.QueryRow(ctx,`SELECT status FROM helpdesk_requests WHERE id=$1 FOR UPDATE`,id).Scan(&status);err==pgx.ErrNoRows{return nil,hd.ErrNotFound}else if err!=nil{return nil,err};if status!="new"&&status!="under_review"&&status!="deferred"&&status!="accepted"{return nil,hd.ErrConflict}
 var exists bool;if err:=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM tasks WHERE id=$1 AND type='standard' AND archived_at IS NULL)`,task).Scan(&exists);err!=nil{return nil,err};if !exists{return nil,hd.ErrNotFound}
 // Повторная привязка считается успешной: клиент может безопасно повторить запрос после сетевого сбоя.
 var alreadyLinked bool
 if err:=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM helpdesk_request_tasks WHERE request_id=$1 AND task_id=$2)`,id,task).Scan(&alreadyLinked);err!=nil{return nil,err}
 if alreadyLinked{if err:=tx.Commit(ctx);err!=nil{return nil,err};return r.Get(ctx,id)}
 _,err=tx.Exec(ctx,`INSERT INTO helpdesk_request_tasks(request_id,task_id,linked_by) VALUES($1,$2,$3)`,id,task,actor);if err!=nil{return nil,hd.ErrConflict}
 if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_request_events(request_id,actor_id,event_type,new_value) VALUES($1,$2,'task_linked',jsonb_build_object('task_id',$3::text))`,id,actor,task);err!=nil{return nil,err}
 if status=="new"||status=="under_review"||status=="deferred"{
  if _,err=tx.Exec(ctx,`UPDATE helpdesk_requests SET status='accepted',deferred_until=NULL,next_reminder_at=NULL,accepted_by=$2,updated_at=NOW() WHERE id=$1`,id,actor);err!=nil{return nil,err}
  oldJSON,_:=json.Marshal(map[string]string{"status":status});newJSON,_:=json.Marshal(map[string]string{"status":"accepted"})
  if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_request_events(request_id,actor_id,event_type,old_value,new_value) VALUES($1,$2,'status_changed',$3::jsonb,$4::jsonb)`,id,actor,oldJSON,newJSON);err!=nil{return nil,err}
  var submitter string
  if err=tx.QueryRow(ctx,`SELECT submitter_id::text FROM helpdesk_requests WHERE id=$1`,id).Scan(&submitter);err!=nil{return nil,err}
  if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_submitter_notifications(submitter_id,request_id,title,message) VALUES($1,$2,'Заявка принята','На основании заявки создана задача. Заявка автоматически переведена в работу.')`,submitter,id);err!=nil{return nil,err}
  status="accepted"
 }
 if status=="accepted"{
  var pending int
  if err=tx.QueryRow(ctx,`SELECT COUNT(*) FROM helpdesk_request_tasks l JOIN tasks t ON t.id=l.task_id WHERE l.request_id=$1 AND t.status<>'successful'`,id).Scan(&pending);err!=nil{return nil,err}
  if pending==0{
   if _,err=tx.Exec(ctx,`UPDATE helpdesk_requests SET status='completed',completed_at=NOW(),updated_at=NOW() WHERE id=$1`,id);err!=nil{return nil,err}
   if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_request_events(request_id,actor_id,event_type,old_value,new_value) VALUES($1,$2,'completed_automatically','{"status":"accepted"}'::jsonb,'{"status":"completed"}'::jsonb)`,id,actor);err!=nil{return nil,err}
   var submitter string
   if err=tx.QueryRow(ctx,`SELECT submitter_id::text FROM helpdesk_requests WHERE id=$1`,id).Scan(&submitter);err!=nil{return nil,err}
   if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_submitter_notifications(submitter_id,request_id,title,message) VALUES($1,$2,'Заявка выполнена','Все связанные задачи успешно завершены.')`,submitter,id);err!=nil{return nil,err}
  }
 }
 if err=tx.Commit(ctx);err!=nil{return nil,err};return r.Get(ctx,id)
}
func(r *HelpdeskRepository)UnlinkTask(ctx context.Context,id,task,actor string)error{
 tx,err:=r.pool.Begin(ctx);if err!=nil{return err};defer tx.Rollback(ctx)
 var status string
 if err=tx.QueryRow(ctx,`SELECT status FROM helpdesk_requests WHERE id=$1 FOR UPDATE`,id).Scan(&status);err==pgx.ErrNoRows{return hd.ErrNotFound}else if err!=nil{return err}
 if status!="new"&&status!="under_review"&&status!="deferred"&&status!="accepted"{return hd.ErrConflict}
 tag,err:=tx.Exec(ctx,`DELETE FROM helpdesk_request_tasks WHERE request_id=$1 AND task_id=$2`,id,task);if err!=nil{return err}
 if tag.RowsAffected()==0{return hd.ErrNotFound}
 if _,err=tx.Exec(ctx,`INSERT INTO helpdesk_request_events(request_id,actor_id,event_type,new_value) VALUES($1,$2,'task_unlinked',jsonb_build_object('task_id',$3::text))`,id,actor,task);err!=nil{return err}
 return tx.Commit(ctx)
}
func(r *HelpdeskRepository)Events(ctx context.Context,id string)([]hd.Event,error){
 rows,err:=r.pool.Query(ctx,`SELECT id::text,actor_id::text,event_type,COALESCE(old_value::text,''),COALESCE(new_value::text,''),COALESCE(reason,''),created_at FROM helpdesk_request_events WHERE request_id=$1 ORDER BY created_at DESC,id DESC`,id);if err!=nil{return nil,err};defer rows.Close();out:=make([]hd.Event,0)
 for rows.Next(){var e hd.Event;if err:=rows.Scan(&e.ID,&e.ActorID,&e.Type,&e.OldValue,&e.NewValue,&e.Reason,&e.CreatedAt);err!=nil{return nil,err};out=append(out,e)};return out,rows.Err()
}
// PublicRequests возвращает заявителю только безопасную сводку его обращений.
func(r *HelpdeskRepository)PublicRequests(ctx context.Context,hash string)([]hd.PublicRequest,error){
 rows,err:=r.pool.Query(ctx,`SELECT q.id::text,q.title,q.impact,q.status,q.submitted_at,q.next_reminder_at
 FROM helpdesk_requests q
 JOIN helpdesk_submitters s ON s.id=q.submitter_id
 WHERE s.is_active=TRUE AND (s.access_token_hash=$1 OR EXISTS(SELECT 1 FROM helpdesk_submitter_token_history h WHERE h.submitter_id=s.id AND h.token_hash=$1))
 ORDER BY q.submitted_at DESC,q.id DESC`,hash)
 if err!=nil{return nil,fmt.Errorf("list public helpdesk requests: %w",err)}
 defer rows.Close()
 out:=make([]hd.PublicRequest,0)
 for rows.Next(){
  var q hd.PublicRequest
  if err:=rows.Scan(&q.ID,&q.Title,&q.Impact,&q.Status,&q.SubmittedAt,&q.NextReminderAt);err!=nil{return nil,err}
  fullRequest:=hd.Request{ID:q.ID}
  if err:=r.loadAttachments(ctx,&fullRequest);err!=nil{return nil,err}
  q.Attachments=fullRequest.Attachments
  out=append(out,q)
 }
 return out,rows.Err()
}
func(r *HelpdeskRepository)PublicNotifications(ctx context.Context,hash string)([]hd.Notification,error){
 rows,err:=r.pool.Query(ctx,`SELECT n.id::text,n.request_id::text,n.meeting_id::text,n.title,n.message,n.created_at,n.read_at FROM helpdesk_submitter_notifications n JOIN helpdesk_submitters s ON s.id=n.submitter_id WHERE s.is_active=TRUE AND (s.access_token_hash=$1 OR EXISTS(SELECT 1 FROM helpdesk_submitter_token_history h WHERE h.submitter_id=s.id AND h.token_hash=$1)) ORDER BY n.created_at DESC LIMIT 100`,hash);if err!=nil{return nil,err};defer rows.Close();out:=make([]hd.Notification,0)
 for rows.Next(){var n hd.Notification;if err:=rows.Scan(&n.ID,&n.RequestID,&n.MeetingID,&n.Title,&n.Message,&n.CreatedAt,&n.ReadAt);err!=nil{return nil,err};out=append(out,n)};return out,rows.Err()
}
func(r *HelpdeskRepository)MarkPublicNotificationsRead(ctx context.Context,hash string)error{_,err:=r.pool.Exec(ctx,`UPDATE helpdesk_submitter_notifications n SET read_at=COALESCE(read_at,NOW()) FROM helpdesk_submitters s WHERE s.id=n.submitter_id AND s.is_active=TRUE AND (s.access_token_hash=$1 OR EXISTS(SELECT 1 FROM helpdesk_submitter_token_history h WHERE h.submitter_id=s.id AND h.token_hash=$1)) AND n.read_at IS NULL`,hash);return err}
func(r *HelpdeskRepository)ProcessDueReminders(ctx context.Context)(int64,error){
 tx,err:=r.pool.Begin(ctx);if err!=nil{return 0,err};defer tx.Rollback(ctx)
 tag,err:=tx.Exec(ctx,`WITH due AS (
  SELECT id,submitter_id FROM helpdesk_requests
  WHERE status='deferred' AND next_reminder_at<=NOW()
  FOR UPDATE SKIP LOCKED
 ), changed AS (
  UPDATE helpdesk_requests q SET status='under_review',deferred_until=NULL,next_reminder_at=NULL,updated_at=NOW()
  FROM due d WHERE q.id=d.id RETURNING q.id,q.submitter_id
 ), events AS (
  INSERT INTO helpdesk_request_events(request_id,event_type,old_value,new_value)
  SELECT id,'reminder_sent','{"status":"deferred"}'::jsonb,'{"status":"under_review"}'::jsonb FROM changed
  RETURNING request_id
 ), admin_notifs AS (
  INSERT INTO notifications(user_id,request_id,type,title,message)
  SELECT u.id,c.id,'helpdesk_reminder','Есть неучтённые заявки','Отложенная заявка возвращена на повторное рассмотрение.'
  FROM users u CROSS JOIN changed c WHERE u.role='admin' AND u.is_active=TRUE
  RETURNING id
 )
 INSERT INTO helpdesk_submitter_notifications(submitter_id,request_id,title,message)
 SELECT c.submitter_id,c.id,'Есть неучтённые заявки','Наступила дата повторного рассмотрения отложенной заявки.'
 FROM changed c JOIN events e ON e.request_id=c.id CROSS JOIN (SELECT COUNT(*) FROM admin_notifs) a`)
 if err!=nil{return 0,err};if err=tx.Commit(ctx);err!=nil{return 0,err};return tag.RowsAffected(),nil
}
var _ hd.Repository=(*HelpdeskRepository)(nil)

func(r *HelpdeskRepository)DeactivateSubmitter(ctx context.Context,id,actor string)error{
 tx,err:=r.pool.Begin(ctx);if err!=nil{return err};defer tx.Rollback(ctx)
 tag,err:=tx.Exec(ctx,`UPDATE helpdesk_submitters SET is_active=FALSE,access_token_ciphertext=NULL,updated_at=NOW() WHERE id=$1 AND is_active=TRUE`,id)
 if err!=nil{return err};if tag.RowsAffected()==0{return hd.ErrNotFound}
 if _,err=tx.Exec(ctx,`DELETE FROM helpdesk_submitter_token_history WHERE submitter_id=$1`,id);err!=nil{return err}
 if _,err=tx.Exec(ctx,`INSERT INTO auth_events(user_id,event_type,success,details) VALUES($1,'helpdesk_submitter_deactivated',TRUE,jsonb_build_object('submitter_id',$2::text))`,actor,id);err!=nil{return err}
 return tx.Commit(ctx)
}
