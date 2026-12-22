import { useEffect, useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Activity, Bell, CalendarClock, FileText, Search, UserRound } from 'lucide-react'
import { api } from '../../api'
import type { GlobalSearchResult } from '../../types'

const labels: Record<GlobalSearchResult['type'], string> = {
  task: 'Задача', comment: 'Комментарий', recurring: 'Повторяющаяся задача',
  person: 'Сотрудник', notification: 'Уведомление', history: 'История изменений',
}
const icons: Record<GlobalSearchResult['type'], typeof Search> = {
  task: FileText, comment: FileText, recurring: CalendarClock,
  person: UserRound, notification: Bell, history: Activity,
}

export function GlobalSearch({ query, onClose, onOpenTask, onOpenRecurring, onOpenPerson, onOpenNotifications }: {
  query: string
  onClose: () => void
  onOpenTask: (id: string) => void
  onOpenRecurring: (query: string) => void
  onOpenPerson: (id: string) => void
  onOpenNotifications: () => void
}) {
  const [debouncedQuery, setDebouncedQuery] = useState('')
  const [selectedIndex, setSelectedIndex] = useState(0)
  const normalized = debouncedQuery
  const search = useQuery({
    queryKey: ['global-search', normalized],
    queryFn: () => api.search(normalized),
    enabled: normalized.length >= 2,
    staleTime: 15_000,
    refetchOnWindowFocus: false,
  })
  const items = search.data?.items ?? []
  const grouped = useMemo(() => items, [items])

  useEffect(() => {
    const timer = window.setTimeout(() => setDebouncedQuery(query.trim()), 180)
    return () => window.clearTimeout(timer)
  }, [query])
  useEffect(() => { setSelectedIndex(0) }, [normalized])

  const openItem = (item: GlobalSearchResult) => {
    if (item.task_id) { onOpenTask(item.task_id); return }
    if (item.type === 'recurring') { onOpenRecurring(item.title); return }
    if (item.type === 'person') { onOpenPerson(item.id); return }
    if (item.type === 'notification') onOpenNotifications()
  }
  useEffect(() => {
    const handleKeys = (event: KeyboardEvent) => {
      if (event.key === 'Escape') { event.preventDefault(); onClose(); return }
      if (event.key === 'ArrowDown' && grouped.length) { event.preventDefault(); setSelectedIndex(index => Math.min(index + 1, grouped.length - 1)) }
      if (event.key === 'ArrowUp' && grouped.length) { event.preventDefault(); setSelectedIndex(index => Math.max(index - 1, 0)) }
      if (event.key === 'Enter' && grouped[selectedIndex]) { event.preventDefault(); openItem(grouped[selectedIndex]) }
    }
    document.addEventListener('keydown', handleKeys)
    return () => document.removeEventListener('keydown', handleKeys)
  }, [grouped, selectedIndex, onClose])

  return <div className="global-search-popover" role="region" aria-label="Результаты поиска">
    <div className="global-search-results">
      {normalized.length < 2 && <div className="global-search-empty">Введите не менее двух символов. Поиск охватывает задачи, комментарии, серии, сотрудников, уведомления и историю.</div>}
      {normalized.length >= 2 && search.isFetching && <div className="global-search-empty">Ищем совпадения…</div>}
      {normalized.length >= 2 && search.error && <div className="global-search-empty error-state">Не удалось выполнить поиск. Попробуйте ещё раз.</div>}
      {normalized.length >= 2 && !search.isFetching && !search.error && grouped.length === 0 && <div className="global-search-empty">Ничего не найдено.</div>}
      {grouped.map((item, index) => {
        const Icon = icons[item.type]
        return <button type="button" key={item.type + item.id} className={'global-search-result '+(selectedIndex === index ? 'selected' : '')} onMouseEnter={() => setSelectedIndex(index)} onClick={() => openItem(item)}>
          <span className="global-search-result-icon"><Icon size={16}/></span>
          <span className="global-search-result-copy"><b>{item.title}</b><small>{item.subtitle || labels[item.type]}</small></span>
          <span className="global-search-result-type">{labels[item.type]}</span>
        </button>
      })}
    </div>
  </div>
}
