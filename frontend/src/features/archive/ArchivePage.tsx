import { Archive, CalendarDays, RotateCcw } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { api } from '../../api'
import { PRIORITY_LABELS, STATUS_LABELS, type Task } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'

function dateLabel(value?:string|null){return value?new Date(value).toLocaleDateString('ru-RU'):'—'}

export function ArchivePage({ onOpen }: { onOpen: (task: Task) => void }) {
  const query = useQuery({
    queryKey: ['archive'],
    queryFn: () => api.tasks(new URLSearchParams({ limit: '100', include_archived: 'true', type: 'standard' })),
  })
  const items = query.data?.items.filter(task => Boolean(task.archived_at)) ?? []
  return <div className="page-stack archive-page">
    <PageHeading title="Архив" subtitle={`Архивные задачи · ${items.length}`} />
    <section className="panel archive-panel">
      {query.isLoading?<div className="empty-state">Загружаем архив…</div>:query.error?<div className="empty-state error-state">Не удалось загрузить архив.</div>:items.length===0?<div className="archive-empty"><Archive size={30}/><b>Архив пуст</b><p>Задачи, отправленные в архив, появятся здесь. Их можно открыть и восстановить.</p></div>:
        <div className="archive-list">{items.map(task=><button type="button" className="archive-row" key={task.id} onClick={()=>onOpen(task)}>
          <span className="archive-row-icon"><Archive size={17}/></span>
          <span className="archive-row-main"><b>{task.title}</b><small>#{task.id.slice(0,8).toUpperCase()} · {STATUS_LABELS[task.status]}</small></span>
          <span className={'priority priority-'+task.priority}><i/>{PRIORITY_LABELS[task.priority]}</span>
          <span className="archive-row-date"><small>В архиве</small><b>{dateLabel(task.archived_at)}</b></span>
          <span className="archive-row-action"><RotateCcw size={15}/>Открыть</span>
        </button>)}</div>}
    </section>
  </div>
}
