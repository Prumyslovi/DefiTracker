import { useEffect, useMemo, useRef, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Activity, Bell, CalendarClock, FileText, Search, UserRound, X } from 'lucide-react'
import { api } from '../../api'
import type { GlobalSearchResult } from '../../types'

const labels: Record<GlobalSearchResult['type'], string> = {
  task: 'Задача',
  comment: 'Комментарий',
  recurring: 'Повторяющаяся задача',
  person: 'Сотрудник',
  notification: 'Уведомление',
  history: 'История изменений',
}
const icons: Record<GlobalSearchResult['type'], typeof Search> = {
  task: FileText, comment: FileText, recurring: CalendarClock,
  person: UserRound, notification: Bell, history: Activity,
}

export function GlobalSearch({ onClose, onOpenTask, onOpenRecurring, onOpenPerson, onOpenNotifications }: {
  onClose: () => void
  onOpenTask: (id: string) => void
  onOpenRecurring: (query: string) => void
  onOpenPerson: (id: string) => void
  onOpenNotifications: () => void
}) {
  const [query, setQuery] = useState('')
  const [debouncedQuery, setDebouncedQuery] = useState('')
  const [selectedIndex, setSelectedIndex] = useState(0)
  const inputRef = useRef<HTMLInputElement>(null)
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

  useEffect(() => { inputRef.current?.focus() }, [])
  // Небольшая задержка не позволяет отправлять запрос на сервер после каждого нажатия клавиши.
  useEffect(() => { const timer = window.setTimeout(() => setDebouncedQuery(query.trim()), 180); return () => window.clearTimeout(timer) }, [query])
  useEffect(() => { setSelectedIndex(0) }, [normalized])

  const openItem = (item: GlobalSearchResult) => {
    if (item.task_id) { onOpenTask(item.task_id); return }
    if (item.type === 'recurring') { onOpenRecurring(item.title); return }
    if (item.type === 'person') { onOpenPerson(item.id); return }
    if (item.type === 'notification') { onOpenNotifications(); return }
  }

  return <div className="modal-backdrop global-search-backdrop" onMouseDown={event => { if (event.target === event.currentTarget) onClose() }}>
    <section className="global-search-dialog" role="dialog" aria-modal="true" aria-label="Поиск по рабочему пространству">
      <label className="global-search-input"><Search size={19}/><input ref={inputRef} value={query} maxLength={100} placeholder="Задачи, комментарии, сотрудники, история…" onChange={event => setQuery(event.target.value)} onKeyDown={event => {
        if (event.key === 'Escape') { event.preventDefault(); onClose() }
        if (event.key === 'ArrowDown' && grouped.length) { event.preventDefault(); setSelectedIndex(value => Math.min(value + 1, grouped.length - 1)) }
        if (event.key === 'ArrowUp' && grouped.length) { event.preventDefault(); setSelectedIndex(value => Math.max(value - 1, 0)) }
        if (event.key === 'Enter' && grouped[selectedIndex]) { event.preventDefault(); openItem(grouped[selectedIndex]) }
      }}/><kbd>Esc</kbd><button type="button" className="icon-btn" onClick={onClose} aria-label="Закрыть поиск"><X size={17}/></button></label>
      <div className="global-search-results">
        {normalized.length < 2 && <div className="global-search-empty">Введите не менее двух символов. Поиск охватывает задачи, комментарии, повторяющиеся задачи, сотрудников, уведомления и историю.</div>}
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
      <footer className="global-search-footer"><span><kbd>↑</kbd><kbd>↓</kbd> перемещение</span><span><kbd>Enter</kbd> открыть</span><span><kbd>Ctrl</kbd> + <kbd>K</kbd> поиск</span></footer>
    </section>
  </div>
}
