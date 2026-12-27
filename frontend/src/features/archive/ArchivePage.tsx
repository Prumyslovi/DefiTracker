import { Archive, FileText, RotateCcw } from 'lucide-react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api'
import { PRIORITY_LABELS, STATUS_LABELS, type Task, type User } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'

function dateLabel(value?:string|null){return value?new Date(value).toLocaleDateString('ru-RU'):'—'}

export function ArchivePage({ onOpen, user }: { onOpen: (task: Task) => void; user: User }) {
  const queryClient=useQueryClient()
  const query = useQuery({
    queryKey: ['archive'],
    queryFn: () => api.tasks(new URLSearchParams({ limit: '100', include_archived: 'true', type: 'standard' })),
  })
  const items = query.data?.items.filter(task => Boolean(task.archived_at)) ?? []
  const deletedNotes=useQuery({
    queryKey:['archive','deleted-notes'],
    queryFn:api.deletedNotes,
    enabled:user.role==='admin',
  })
  const restore=useMutation({
    mutationFn:api.restoreNote,
    onSuccess:()=>{
      queryClient.invalidateQueries({queryKey:['archive','deleted-notes']})
      queryClient.invalidateQueries({queryKey:['notes']})
    },
  })
  return <div className="page-stack archive-page">
    <PageHeading title="Архив" subtitle={`Архивные задачи · ${items.length}${user.role==='admin'?' · удалённые заметки доступны администратору':''}`} />
    <section className="panel archive-panel">
      {query.isLoading?<div className="empty-state">Загружаем архив…</div>:query.error?<div className="empty-state error-state">Не удалось загрузить архив.</div>:items.length===0?<div className="archive-empty"><Archive size={30}/><b>Архив задач пуст</b><p>Задачи, отправленные в архив, появятся здесь. Их можно открыть и восстановить.</p></div>:
        <div className="archive-list">{items.map(task=><button type="button" className="archive-row" key={task.id} onClick={()=>onOpen(task)}>
          <span className="archive-row-icon"><Archive size={17}/></span>
          <span className="archive-row-main"><b>{task.title}</b><small>#{task.id.slice(0,8).toUpperCase()} · {STATUS_LABELS[task.status]}</small></span>
          <span className={'priority priority-'+task.priority}><i/>{PRIORITY_LABELS[task.priority]}</span>
          <span className="archive-row-date"><small>В архиве</small><b>{dateLabel(task.archived_at)}</b></span>
          <span className="archive-row-action"><RotateCcw size={15}/>Открыть</span>
        </button>)}</div>}
    </section>
    {user.role==='admin'&&<section className="panel archive-panel">
      <div className="panel-heading"><div><h2>Удалённые заметки</h2><p className="muted">Восстановление возвращает заметку владельцу вместе со всеми вложениями.</p></div><span>{deletedNotes.data?.items.length??0}</span></div>
      {deletedNotes.isLoading?<div className="empty-state">Загружаем удалённые заметки…</div>:deletedNotes.error?<div className="empty-state error-state">Не удалось загрузить удалённые заметки.</div>:(deletedNotes.data?.items??[]).length===0?<div className="archive-empty"><FileText size={28}/><b>Удалённых заметок нет</b><p>Удалённые заметки будут доступны здесь для восстановления.</p></div>:
        <div className="archive-list">{deletedNotes.data!.items.map(note=><div className="archive-row" key={note.id}>
          <span className="archive-row-icon"><FileText size={17}/></span>
          <span className="archive-row-main"><b>{note.title}</b><small>{note.owner_last_name} {note.owner_first_name} · вложений: {note.attachments_count}</small></span>
          <span className="archive-row-date"><small>Удалена</small><b>{dateLabel(note.deleted_at)}</b></span>
          <button type="button" className="button secondary small" disabled={restore.isPending} onClick={()=>restore.mutate(note.id)}><RotateCcw size={14}/>Восстановить</button>
        </div>)}</div>}
      {restore.error&&<p className="form-error">Не удалось восстановить заметку. Обновите список и повторите попытку.</p>}
    </section>}
  </div>
}
