import { Archive } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { api } from '../../api'
import { STATUS_LABELS, type Task } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'

export function ArchivePage({ onOpen }: { onOpen: (task: Task) => void }) {
  const query = useQuery({
    queryKey: ['archive'],
    queryFn: () => api.tasks(new URLSearchParams({ limit: '100', include_archived: 'true', type: 'standard' })),
  })
  const items = query.data?.items.filter(task => Boolean(task.archived_at)) ?? []

  return (
    <div className="page-stack">
      <PageHeading title="Архив" subtitle="Архивные задачи не отображаются на общей доске" />
      <section className="panel">
        {query.isLoading ? (
          <div className="empty-state">Загружаем архив…</div>
        ) : query.error ? (
          <div className="empty-state error-state">Не удалось загрузить архив.</div>
        ) : items.length === 0 ? (
          <div className="empty-state">В архиве пока нет задач.</div>
        ) : (
          items.map(task => (
            <button type="button" className="user-row archive-row" key={task.id} onClick={() => onOpen(task)}>
              <Archive size={16} />
              <div>
                <b>{task.title}</b>
                <small>{task.id.slice(0, 8)} · {STATUS_LABELS[task.status]}</small>
              </div>
            </button>
          ))
        )}
      </section>
    </div>
  )
}
