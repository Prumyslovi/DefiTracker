import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Bell, CheckCheck, Inbox } from 'lucide-react'
import { api } from '../../api'
import { PageHeading } from '../../shared/ui/PageHeading'

const TYPE_LABELS:Record<string,string>={deadline_approaching:'Скоро срок',deadline_overdue:'Просрочена задача',task_assigned:'Вам назначили задачу',task_status_changed:'Изменился статус задачи',regular_task_ready:'Наступил срок напоминания',regular_continuation:'Требуется решение по повторению'}
export function NotificationsPage({onOpenTask}:{onOpenTask:(id:string)=>void}){
 const qc=useQueryClient()
 const q=useQuery({queryKey:['notifications'],queryFn:()=>api.notifications()})
 const mark=useMutation({mutationFn:api.markRead,onSuccess:()=>qc.invalidateQueries({queryKey:['notifications']})})
 const all=useMutation({mutationFn:api.markAllRead,onSuccess:()=>qc.invalidateQueries({queryKey:['notifications']})})
 const items=q.data?.items??[]
 return <div className="page-stack">
  <PageHeading title="Уведомления" subtitle={`Непрочитанных: ${q.data?.unread_count??0}`} action={<button className="button secondary" disabled={!q.data?.unread_count||all.isPending} onClick={()=>all.mutate()}><CheckCheck size={15}/>Прочитать все</button>}/>
  {q.isLoading?<section className="panel empty-state">Загружаем уведомления…</section>:q.error?<section className="panel empty-state error-state">Не удалось загрузить уведомления.</section>:items.length===0?<section className="panel notification-empty"><Inbox size={28}/><b>Пока нет уведомлений</b><p>Здесь появятся назначения задач, изменения статусов и напоминания о сроках.</p></section>:<section className="notification-list">{items.map(n=><article className={n.is_read?'notification-item read':'notification-item unread'} key={n.id} title={n.task_id?'Дважды щёлкните, чтобы открыть связанную задачу':'Уведомление'} onDoubleClick={()=>{if(n.task_id){if(!n.is_read)mark.mutate(n.id);onOpenTask(n.task_id)}}}>
   <span className="notification-icon"><Bell size={17}/></span><div className="notification-body"><div className="notification-heading"><span className="notification-type">{TYPE_LABELS[n.type]??'Обновление'}</span>{!n.is_read&&<i className="notification-unread-dot"/>}</div><b>{n.title}</b><p>{n.message}</p><time>{new Date(n.created_at).toLocaleString('ru-RU')}</time></div>
   <div className="notification-actions" onDoubleClick={event=>event.stopPropagation()}>{n.task_id&&<button className="text-button" onClick={()=>{if(!n.is_read)mark.mutate(n.id);onOpenTask(n.task_id!)}}>Открыть задачу</button>}{!n.is_read&&<button className="text-button" onClick={()=>mark.mutate(n.id)}>Прочитано</button>}</div>
  </article>)}</section>}
 </div>
}
