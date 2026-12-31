import {DatePicker} from '../../shared/ui/DatePicker'
import {AppSelect} from '../../shared/ui/AppSelect'
import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { useQuery } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { AlertTriangle, BadgeCheck, CalendarClock, CalendarDays, CirclePlay, CircleX, ClipboardList, ClipboardPenLine, Clock3, FlaskConical, ListTodo } from 'lucide-react'
import { api, fetchAllTasks, getStoredUser } from '../../api'
import { PRIORITY_LABELS, STATUSES, STATUS_LABELS, type Dashboard, type HelpdeskRequest, type Meeting, type Priority, type Task, type TaskStatus } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'
import { dateDaysAgo, toLocalDate } from '../../shared/lib/date'

const STATUS_COLORS: Record<TaskStatus, string> = {
  planned: '#8290A3', in_progress: '#4C9BE8', reassessment: '#E4A84F',
  testing: '#A78BFA', successful: '#35B58A', not_relevant: '#697386',
}
const PRIORITY_COLORS: Record<Priority, string> = {
  undefined: '#8290A3', low: '#8290A3', normal: '#4C9BE8', high: '#E4A84F', critical: '#E46D78',
}
const MEETING_STATUS_LABELS = { scheduled: 'Запланировано', cancelled: 'Отменено' }
function DashboardTaskStatusIcon({status}:{status:TaskStatus}){const icons={planned:CalendarClock,in_progress:CirclePlay,reassessment:ClipboardPenLine,testing:FlaskConical,successful:BadgeCheck,not_relevant:CircleX};const Icon=icons[status];return <Icon size={14} strokeWidth={2.2} className={'calendar-task-status-icon status-'+status} aria-hidden="true"/>}
const MEETING_STATUS_COLORS = { scheduled: '#4C9BE8', cancelled: '#8290A3' }
const MEETING_RESPONSE_LABELS = { pending: 'Ожидает ответа', attending: 'Подтверждено', not_attending: 'Отказ', time_proposed: 'Предложен перенос' }
const MEETING_RESPONSE_COLORS = { pending: '#8290A3', attending: '#35B58A', not_attending: '#E46D78', time_proposed: '#E4A84F' }
const HELPDESK_STATUS_LABELS: Record<string, string> = {
  new: 'Не уточнена', under_review: 'На рассмотрении', accepted: 'Принята',
  rejected: 'Отказ', deferred: 'Отложена', completed: 'Выполнена',
}
const HELPDESK_STATUS_COLORS: Record<string, string> = {
  new: '#E4A84F', under_review: '#4C9BE8', accepted: '#A78BFA',
  rejected: '#E46D78', deferred: '#8290A3', completed: '#35B58A',
}

function Distribution({ title, values, labels, colors, unit = 'задач' }: {
  title: string
  values: Record<string, number>
  labels: Record<string, string>
  colors: Record<string, string>
  unit?: string
}) {
  const entries = Object.entries(values).filter(([, value]) => value > 0)
  const total = entries.reduce((sum, [, value]) => sum + value, 0)
  let offset = 0
  const gradient = entries.map(([key, value]) => {
    const start = offset
    offset += total ? value / total * 100 : 0
    return `${colors[key] ?? '#8290A3'} ${start}% ${offset}%`
  }).join(', ')
  return <section className="panel analytics-distribution">
    <div className="panel-heading"><h2>{title}</h2><span>{total} {unit}</span></div>
    {total === 0 ? <div className="chart-empty">Нет данных для отображения</div> : <div className="distribution-content">
      <div key={entries.map(([key, value]) => key + value).join('-')} className="donut-chart" style={{ background: `conic-gradient(${gradient})` }} role="img" aria-label={`${title}: ${total} ${unit}`}>
        <div className="donut-hole"><strong>{total}</strong><small>всего</small></div>
      </div>
      <div className="distribution-legend">{entries.map(([key, value]) => <div key={key}>
        <i style={{ background: colors[key] ?? '#8290A3' }}/><span>{labels[key] ?? key}</span><b>{value}</b><small>{Math.round(value / total * 100)}%</small>
      </div>)}</div>
    </div>}
  </section>
}

function TrendChart({ data }: { data: Dashboard['trend'] }) {
  const width = 920, height = 250, left = 42, right = 16, top = 18, bottom = 38
  const max = Math.max(1, ...data.flatMap(point => [point.created, point.completed]))
  const x = (index: number) => left + (data.length <= 1 ? 0 : index / (data.length - 1)) * (width - left - right)
  const y = (value: number) => top + (1 - value / max) * (height - top - bottom)
  const line = (key: 'created' | 'completed') => data.map((point, index) => `${x(index)},${y(point[key])}`).join(' ')
  const ticks = Array.from({ length: 5 }, (_, index) => Math.round(max * (4 - index) / 4))
  const labels = data.filter((_, index) => index === 0 || index === data.length - 1 || index % Math.max(1, Math.ceil(data.length / 6)) === 0)
  return <section className="panel analytics-trend">
    <div className="panel-heading"><div><h2>Динамика выполнения</h2><p className="muted">Созданные задачи и завершённые циклы за выбранный период</p></div>
      <div className="chart-legend"><span><i className="legend-created"/>Создано</span><span><i className="legend-completed"/>Завершено</span></div>
    </div>
    {data.length === 0 ? <div className="chart-empty">Нет событий за выбранный период</div> : <div className="line-chart-scroll">
      <svg className="line-chart" viewBox={`0 0 ${width} ${height}`} role="img" aria-label="График создания и завершения задач">
        {ticks.map((tick, index) => <g key={index}><line x1={left} x2={width - right} y1={y(tick)} y2={y(tick)} className="chart-grid-line"/><text x={left - 10} y={y(tick) + 4} textAnchor="end" className="chart-axis-label">{tick}</text></g>)}
        <polyline points={line('created')} className="chart-line-created"/>
        <polyline points={line('completed')} className="chart-line-completed"/>
        {data.map((point, index) => <g key={point.date}>
          <circle cx={x(index)} cy={y(point.created)} r="3" className="chart-point-created"><title>{point.date}: создано {point.created}</title></circle>
          <circle cx={x(index)} cy={y(point.completed)} r="3" className="chart-point-completed"><title>{point.date}: завершено {point.completed}</title></circle>
        </g>)}
        {labels.map(point => { const index = data.indexOf(point); return <text key={point.date} x={x(index)} y={height - 10} textAnchor="middle" className="chart-axis-label">{point.date.slice(5).replace('-', '.')}</text> })}
      </svg>
    </div>}
  </section>
}

function DeadlineChart({ tasks, loading, error }: { tasks: Task[]; loading: boolean; error: boolean }) {
  const priorities: Priority[] = ['critical', 'high', 'normal', 'low', 'undefined']
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const days = Array.from({ length: 14 }, (_, index) => {
    const date = new Date(today)
    date.setDate(today.getDate() + index)
    const key = toLocalDate(date)
    const items = tasks.filter(task => task.planned_due_date?.slice(0, 10) === key)
    return { key, label: date.toLocaleDateString('ru-RU', { day: '2-digit', month: '2-digit' }), items }
  })
  const max = Math.max(1, ...days.map(day => day.items.length))
  return <section className={'panel dashboard-work-widget deadline-chart-widget'+(!loading&&!error&&tasks.length===0?' is-empty':'')}>
    <header><div><h2>Ближайшие сроки</h2>{(loading||error||tasks.length>0)&&<p className="muted">Количество задач по дате дедлайна и приоритету</p>}</div><b>{loading || error ? '—' : tasks.length}</b></header>
    {loading ? <p className="muted">Загружаем задачи…</p> : error ? <p className="form-error">Не удалось загрузить задачи.</p> : tasks.length === 0 ? null : <>
      <div className="deadline-chart">{days.map(day => <div className="deadline-chart-column" key={day.key} title={day.items.map(task => task.title).join('\n')}>
        <b>{day.items.length}</b><div className="deadline-chart-stack" style={{ height: (day.items.length / max * 112) + 'px' }}>
          {priorities.map(priority => { const count = day.items.filter(task => task.priority === priority).length; return count ? <i key={priority} style={{ height: (count / day.items.length * 100) + '%', background: PRIORITY_COLORS[priority] }}/> : null })}
        </div><small>{day.label}</small>
      </div>)}</div>
      <div className="deadline-chart-legend">{priorities.map(priority => <span key={priority}><i style={{ background: PRIORITY_COLORS[priority] }}/>{PRIORITY_LABELS[priority]}</span>)}</div>
    </>}
  </section>
}

function MetricCard({ label, value, detail, icon: Icon, tone }: {
  label: string; value: number | string; detail: string; icon: typeof ListTodo; tone: string
}) {
  return <article className={`analytics-kpi ${tone}`}>
    <div className="analytics-kpi-top"><span>{label}</span><i><Icon size={18}/></i></div>
    <strong>{typeof value === 'number' ? value.toLocaleString('ru-RU') : value}</strong><small>{detail}</small>
  </article>
}

function ExpandedWidgetDialog({ title, children, onClose }: { title: string; children: ReactNode; onClose: () => void }) {
  const dialogRef = useRef<HTMLElement>(null)
  useEffect(() => {
    const previousFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    dialogRef.current?.querySelector<HTMLElement>('button, a[href], input, select, textarea, [tabindex]:not([tabindex="-1"])')?.focus()
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') { event.preventDefault(); onClose(); return }
      if (event.key !== 'Tab' || !dialogRef.current) return
      const focusable = [...dialogRef.current.querySelectorAll<HTMLElement>('button:not(:disabled),a[href],input:not(:disabled),select:not(:disabled),textarea:not(:disabled),[tabindex]:not([tabindex="-1"])')]
      if (!focusable.length) { event.preventDefault(); dialogRef.current.focus(); return }
      const first = focusable[0]
      const last = focusable[focusable.length - 1]
      if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last.focus() }
      else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first.focus() }
    }
    document.addEventListener('keydown', handleKeyDown)
    return () => {
      document.removeEventListener('keydown', handleKeyDown)
      document.body.style.overflow = previousOverflow
      previousFocus?.focus()
    }
  }, [onClose])
  return createPortal(<div className="modal-backdrop dashboard-widget-backdrop" onMouseDown={event => { if (event.target === event.currentTarget) onClose() }}>
    <section ref={dialogRef} className="filter-modal dashboard-widget-dialog" role="dialog" aria-modal="true" aria-labelledby="dashboard-widget-dialog-title" tabIndex={-1}>
      <header className="dialog-header"><div><div className="eyebrow">ПОЛНЫЙ СПИСОК</div><h2 id="dashboard-widget-dialog-title">{title}</h2></div><button type="button" className="icon-btn" onClick={onClose} aria-label="Закрыть">×</button></header>
      <div className="dashboard-widget-dialog-content">{children}</div>
    </section>
  </div>, document.body)
}

function TaskWidget({ title, description, tasks, loading, error, onOpen }: {
  title: string; description: string; tasks: Task[]; loading: boolean; error: boolean; onOpen: (id: string) => void
}) {
  const [expanded, setExpanded] = useState(false)
  const rows = (items: Task[]) => items.map(task => <button type="button" className="dashboard-work-row" key={task.id} onClick={() => { setExpanded(false); onOpen(task.id) }}>
    <span><b><DashboardTaskStatusIcon status={task.status}/>{task.title}</b><small>{STATUS_LABELS[task.status]} · {PRIORITY_LABELS[task.priority]}{task.planned_due_date ? ' · срок ' + String(task.planned_due_date).slice(0, 10) : ' · без срока'}</small></span>
    <i className={`priority-dot priority-${task.priority}`}/>
  </button>)
  return <section className={'panel dashboard-work-widget'+(!loading&&!error&&tasks.length===0?' is-empty':'')}>
    <header><div><h2>{title}</h2>{(loading||error||tasks.length>0)&&<p className="muted">{description}</p>}</div><b>{loading || error ? '—' : tasks.length}</b></header>
    {loading ? <p className="muted">Загружаем задачи…</p> : error ? <p className="form-error">Не удалось загрузить задачи.</p> : tasks.length === 0 ? null : <>{rows(tasks.slice(0, 4))}{tasks.length > 4 && <button type="button" className="task-calendar-more" onClick={() => setExpanded(true)}>Ещё ({tasks.length - 4})</button>}</>}
    {expanded && <ExpandedWidgetDialog title={title} onClose={() => setExpanded(false)}>{rows(tasks)}</ExpandedWidgetDialog>}
  </section>
}

function MeetingWidget({ title, description, meetings, loading, error, onOpen }: {
  title: string; description: string; meetings: Meeting[]
  loading: boolean; error: boolean; onOpen: (id: string) => void
}) {
  const [expanded, setExpanded] = useState(false)
  const rows = (items: Meeting[]) => items.map(meeting => <button type="button" className="dashboard-work-row" key={meeting.id} onClick={() => { setExpanded(false); onOpen(meeting.id) }}>
    <span><b><CalendarClock size={13}/>{meeting.title}</b><small>{new Date(meeting.starts_at).toLocaleString('ru-RU', { dateStyle: 'short', timeStyle: 'short' })} · {Math.round((new Date(meeting.ends_at).getTime() - new Date(meeting.starts_at).getTime()) / 60000)} мин.</small></span>
  </button>)
  return <section className={'panel dashboard-work-widget'+(!loading&&!error&&meetings.length===0?' is-empty':'')}>
    <header><div><h2>{title}</h2>{(loading||error||meetings.length>0)&&<p className="muted">{description}</p>}</div><b>{loading || error ? '—' : meetings.length}</b></header>
    {loading ? <p className="muted">Загружаем встречи…</p> : error ? <p className="form-error">Не удалось загрузить встречи.</p> : meetings.length === 0 ? null : <>{rows(meetings.slice(0, 4))}{meetings.length > 4 && <button type="button" className="task-calendar-more" onClick={() => setExpanded(true)}>Ещё ({meetings.length - 4})</button>}</>}
    {expanded && <ExpandedWidgetDialog title={title} onClose={() => setExpanded(false)}>{rows(meetings)}</ExpandedWidgetDialog>}
  </section>
}

function HelpdeskWidget({ requests, loading, error, onOpen }: {
  requests: HelpdeskRequest[]; loading: boolean; error: boolean; onOpen: (id: string) => void
}) {
  const [expanded, setExpanded] = useState(false)
  const rows = (items: HelpdeskRequest[]) => items.map(request => <button type="button" className="dashboard-work-row" key={request.id} onClick={() => { setExpanded(false); onOpen(request.id) }}>
    <span><b>{request.title}</b><small>{request.first_name} {request.last_name} · {HELPDESK_STATUS_LABELS[request.status] ?? request.status} · {request.impact}{(request.next_reminder_at || request.deferred_until) ? ' · напомнить ' + String(request.next_reminder_at || request.deferred_until).slice(0, 10) : ''}</small></span>
  </button>)
  return <section className={'panel dashboard-work-widget'+(!loading&&!error&&requests.length===0?' is-empty':'')}>
    <header><div><h2>Заявки, требующие внимания</h2>{(loading||error||requests.length>0)&&<p className="muted">Новые, рассматриваемые и отложенные с наступившим напоминанием</p>}</div><b>{loading || error ? '—' : requests.length}</b></header>
    {loading ? <p className="muted">Загружаем заявки…</p> : error ? <p className="form-error">Не удалось загрузить заявки.</p> : requests.length === 0 ? null : <>{rows(requests.slice(0, 4))}{requests.length > 4 && <button type="button" className="task-calendar-more" onClick={() => setExpanded(true)}>Ещё ({requests.length - 4})</button>}</>}
    {expanded && <ExpandedWidgetDialog title="Заявки, требующие внимания" onClose={() => setExpanded(false)}>{rows(requests)}</ExpandedWidgetDialog>}
  </section>
}

export function AnalyticsPage() {
  const [periodMode, setPeriodMode] = useState<'day' | 'week' | 'two_weeks' | 'month' | 'custom' | 'all'>('month')
  const [customFrom, setCustomFrom] = useState(() => dateDaysAgo(toLocalDate(new Date()), 29))
  const [customTo, setCustomTo] = useState(() => toLocalDate(new Date()))
  const currentUser = getStoredUser()
  const [employee, setEmployee] = useState(() => currentUser?.role === 'admin' ? '' : currentUser?.id ?? '')
  const navigate = useNavigate()
  const directory = useQuery({ queryKey: ['directory'], queryFn: api.directory })
  const dashboardTasksQuery = useQuery({ queryKey: ['dashboard-tasks'], queryFn: () => fetchAllTasks(new URLSearchParams({ type: 'standard' })), refetchInterval: 60000 })
  const meetingsQuery = useQuery({ queryKey: ['dashboard-meetings'], queryFn: api.meetings, refetchInterval: 60000 })
  const helpdeskQuery = useQuery({ queryKey: ['dashboard-helpdesk'], queryFn: api.helpdeskRequests, enabled: currentUser?.role === 'admin', refetchInterval: 30000 })
  const period = useMemo(() => {
    const end = toLocalDate(new Date())
    if (periodMode === 'all') return { from: '1970-01-01', to: end }
    if (periodMode === 'custom') { const from = customFrom || end; const requestedTo = customTo || end; return { from, to: requestedTo >= from ? requestedTo : from } }
    const days = periodMode === 'day' ? 0 : periodMode === 'week' ? 6 : periodMode === 'two_weeks' ? 13 : 29
    return { from: dateDaysAgo(end, days), to: end }
  }, [periodMode, customFrom, customTo])
  const periodDays = Math.max(1, Math.floor((new Date(period.to + 'T00:00:00').getTime() - new Date(period.from + 'T00:00:00').getTime()) / 86400000) + 1)
  const query = useQuery({
    queryKey: ['dashboard', period.from, period.to, employee],
    queryFn: () => api.dashboard(period.from, period.to, employee),
    refetchInterval: 60000,
  })
  const data = query.data
  const selectedEmployee = directory.data?.items.find(person => person.id === employee)
  const allTasks = dashboardTasksQuery.data ?? []
  const teamTasks = allTasks.filter(task => !employee || task.assignee_ids.includes(employee))
  const isOpenTask = (task: Task) => !['successful', 'not_relevant'].includes(task.status)
  const today = toLocalDate(new Date())
  const deadlineLimit = new Date()
  deadlineLimit.setDate(deadlineLimit.getDate() + 14)
  const deadlineEnd = toLocalDate(deadlineLimit)
  const dueOrder = (a: Task, b: Task) => (a.planned_due_date ?? '9999-12-31').localeCompare(b.planned_due_date ?? '9999-12-31')
  const urgencyOrder = (a: Task, b: Task) => {
    const overdueA = Boolean(a.planned_due_date && String(a.planned_due_date).slice(0, 10) < today)
    const overdueB = Boolean(b.planned_due_date && String(b.planned_due_date).slice(0, 10) < today)
    if (overdueA !== overdueB) return overdueA ? -1 : 1
    const rank: Record<string, number> = { critical: 0, high: 1, normal: 2, low: 3, undefined: 4 }
    return (rank[a.priority] ?? 4) - (rank[b.priority] ?? 4) || dueOrder(a, b)
  }
  const focusTasks = teamTasks.filter(task => isOpenTask(task)).sort(dueOrder)
  const hotTasks = teamTasks.filter(task => isOpenTask(task) && (
    ['critical', 'high'].includes(task.priority) || Boolean(task.planned_due_date && String(task.planned_due_date).slice(0, 10) < today)
  )).sort(urgencyOrder)
  const planningTasks = teamTasks.filter(task => task.status === 'planned').sort(dueOrder)
  const unassignedTasks = allTasks.filter(task => task.assignee_ids.length === 0 && isOpenTask(task)).sort(urgencyOrder)
  const upcomingDeadlines = teamTasks.filter(task => Boolean(task.planned_due_date) && isOpenTask(task) && String(task.planned_due_date).slice(0, 10) >= today && String(task.planned_due_date).slice(0, 10) <= deadlineEnd).sort(dueOrder)
  const teamMeetings = (meetingsQuery.data?.items ?? []).filter(meeting => !employee || meeting.internal_participants.some(person => person.user_id === employee && person.response !== 'not_attending'))
  const upcomingMeetings = teamMeetings.filter(meeting => meeting.status === 'scheduled' && new Date(meeting.starts_at).getTime() >= Date.now() && new Date(meeting.starts_at).getTime() <= deadlineLimit.getTime()).sort((a, b) => a.starts_at.localeCompare(b.starts_at))
  const todayMeetings = teamMeetings.filter(meeting => meeting.status === 'scheduled' && toLocalDate(new Date(meeting.starts_at)) === today)
  const allRequests = helpdeskQuery.data?.items ?? []
  const now = Date.now()
  const requestsNeedingAttention = allRequests.filter(request =>
    request.status === 'new' || request.status === 'under_review' ||
    (request.status === 'deferred' && ((Boolean(request.next_reminder_at) && new Date(request.next_reminder_at!).getTime() <= now) || (Boolean(request.deferred_until) && new Date(request.deferred_until!).getTime() <= now)))
  ).sort((a, b) => {
    const priority = (request: HelpdeskRequest) => request.status === 'new' ? 0 : request.status === 'under_review' ? 1 : 2
    const due = (request: HelpdeskRequest) => { const values = [request.next_reminder_at, request.deferred_until].filter((value): value is string => Boolean(value)).map(value => new Date(value).getTime()); return values.length ? Math.min(...values) : new Date(request.submitted_at).getTime() }
    return priority(a) - priority(b) || due(a) - due(b)
  })
  const requestsAwaiting = allRequests.filter(request => request.status === 'new' || request.status === 'under_review').length
  const requestCounts = Object.fromEntries(Object.keys(HELPDESK_STATUS_LABELS).map(status => [status, allRequests.filter(request => request.status === status).length]))
  const activeStatuses = STATUSES.filter(status => status !== 'successful' && status !== 'not_relevant')
  const taskTotal = (person: Dashboard['employee_load'][number]) => activeStatuses.reduce((sum, status) => sum + (person.tasks_by_status?.[status] ?? 0), 0)
  const openTask = (id: string) => window.dispatchEvent(new CustomEvent('defitracker:open-task', { detail: { id } }))
  const openMeeting = (id: string) => navigate('/meetings?meeting=' + encodeURIComponent(id))
  const openRequest = (id: string) => navigate('/helpdesk?request=' + encodeURIComponent(id))

  return <div className="page-stack analytics-page">
    <PageHeading title="Дашборд" subtitle="Текущая рабочая ситуация команды: задачи, сроки, встречи и обращения"/>
    <div className="analytics-toolbar">
      <label><span>Сотрудник</span><AppSelect value={employee} onChange={event => setEmployee(event.target.value)}>
        <option value="">Вся команда</option>{directory.data?.items.map(person => <option key={person.id} value={person.id}>{person.first_name} {person.last_name}</option>)}
      </AppSelect></label>
      <label><span>Период аналитики</span><AppSelect value={periodMode} onChange={event => setPeriodMode(event.target.value as typeof periodMode)}>
        <option value="day">День</option><option value="week">Неделя</option><option value="two_weeks">Две недели</option><option value="month">Месяц</option><option value="custom">Произвольный период</option><option value="all">За всё время</option>
      </AppSelect></label>
      {periodMode === 'custom' && <><label><span>С даты</span><DatePicker value={customFrom} max={customTo} onChange={setCustomFrom}/></label><label><span>По дату</span><DatePicker value={customTo} min={customFrom} onChange={setCustomTo}/></label></>}
      <div className="analytics-period"><small>Период аналитики · московское время</small><b>{period.from} — {period.to}</b><small>Очереди задач и встреч показывают текущее состояние</small></div>
    </div>

    {query.isLoading ? <div className="empty-state">Загружаем показатели…</div> : query.error ? <div className="empty-state error-state">Не удалось загрузить показатели. Проверьте соединение и повторите попытку.</div> : data && <>
      <div className="analytics-kpi-grid">
        <MetricCard label="Активные задачи" value={data.open_tasks} detail={selectedEmployee ? 'Назначены выбранному сотруднику' : 'По всей команде · текущее состояние'} icon={ListTodo} tone="tone-blue"/>
        <MetricCard label="Просрочено" value={data.overdue_tasks} detail="Среди активных задач" icon={AlertTriangle} tone="tone-red"/>
        {currentUser?.role === 'admin' && <MetricCard label="Заявки ожидают" value={helpdeskQuery.isLoading ? "…" : helpdeskQuery.isError ? "—" : requestsAwaiting} detail={helpdeskQuery.isError ? "Не удалось загрузить заявки" : "Не уточнены или на рассмотрении"} icon={ClipboardList} tone="tone-violet"/>}
        <MetricCard label="Встречи сегодня" value={meetingsQuery.isLoading ? "…" : meetingsQuery.isError ? "—" : todayMeetings.length} detail={meetingsQuery.isError ? "Не удалось загрузить встречи" : "Запланированные встречи"} icon={CalendarDays} tone="tone-green"/>
      </div>

      <section className="panel analytics-load">
        <div className="panel-heading"><div><h2>Загруженность по участникам</h2><p className="muted">Активные задачи по статусам и время встреч за выбранный период</p></div><span>{data.employee_load.length} сотрудников</span></div>
        {data.employee_load.length === 0 ? <div className="chart-empty">Нет сотрудников для отображения</div> : <div className="employee-load-list">{data.employee_load.map(person => {
          const total = taskTotal(person)
          const meetings = person.meetings_count
          const meetingHours = (person.meetings_minutes / 60).toLocaleString('ru-RU', { maximumFractionDigits: 1 })
          return <button type="button" className="employee-load-row dashboard-employee-button" key={person.user_id} onClick={() => setEmployee(person.user_id)}>
            <div className="employee-load-heading"><b>{person.first_name} {person.last_name}</b><span>{person.open_tasks} активных задач · {meetings} встреч · {meetingHours} ч.</span></div>
            <div className="employee-load-track" role="img" aria-label={person.last_name + ' ' + person.first_name + ': ' + activeStatuses.map(status => STATUS_LABELS[status] + ' — ' + (person.tasks_by_status?.[status] ?? 0)).join(', ')}>
              {activeStatuses.map(status => { const count = person.tasks_by_status?.[status] ?? 0; return count > 0 ? <i key={status} title={STATUS_LABELS[status] + ': ' + count} style={{ width: (count / Math.max(1, total) * 100) + '%', background: STATUS_COLORS[status] }}/> : null })}
            </div>
            <div className="employee-load-counts">{activeStatuses.filter(status => (person.tasks_by_status?.[status] ?? 0) > 0).map(status => <span key={status}><i style={{ background: STATUS_COLORS[status] }}/>{STATUS_LABELS[status]}: <b>{person.tasks_by_status?.[status]}</b></span>)}{person.overdue_tasks > 0 && <span className="employee-load-overdue">Просрочено: <b>{person.overdue_tasks}</b></span>}</div>
            {Object.values(person.meetings_by_status ?? {}).some(count => (count ?? 0) > 0) && <div className="employee-load-counts">{Object.entries(MEETING_STATUS_LABELS).map(([status, label]) => { const count = person.meetings_by_status?.[status as keyof typeof MEETING_STATUS_LABELS] ?? 0; return count > 0 ? <span key={status}><i style={{ background: MEETING_STATUS_COLORS[status as keyof typeof MEETING_STATUS_LABELS] }}/>{label}: <b>{count}</b></span> : null })}</div>}
            {Object.values(person.meetings_by_response ?? {}).some(count => (count ?? 0) > 0) && <div className="employee-load-counts">{Object.entries(MEETING_RESPONSE_LABELS).map(([response, label]) => { const count = person.meetings_by_response?.[response as keyof typeof MEETING_RESPONSE_LABELS] ?? 0; return count > 0 ? <span key={response}><i style={{ background: MEETING_RESPONSE_COLORS[response as keyof typeof MEETING_RESPONSE_LABELS] }}/>{label}: <b>{count}</b></span> : null })}</div>}
          </button>
        })}</div>}
      </section>

      <div className="dashboard-primary-grid">
        <TaskWidget title="Горячие задачи" description="Просроченные, критические и высокого приоритета" tasks={hotTasks} loading={dashboardTasksQuery.isLoading} error={dashboardTasksQuery.isError} onOpen={openTask}/>
        <DeadlineChart tasks={upcomingDeadlines} loading={dashboardTasksQuery.isLoading} error={dashboardTasksQuery.isError}/>
        <TaskWidget title={employee ? 'Задачи сотрудника' : 'Задачи команды'} description={employee && selectedEmployee ? 'Открытые задачи: ' + selectedEmployee.last_name + ' ' + selectedEmployee.first_name : 'Все открытые задачи команды'} tasks={focusTasks} loading={dashboardTasksQuery.isLoading} error={dashboardTasksQuery.isError} onOpen={openTask}/>
        <TaskWidget title="Планирование" description="Задачи в статусе «Запланировано»" tasks={planningTasks} loading={dashboardTasksQuery.isLoading} error={dashboardTasksQuery.isError} onOpen={openTask}/>
        <TaskWidget title="Без исполнителя" description="По всей команде · активные задачи без назначенного исполнителя" tasks={unassignedTasks} loading={dashboardTasksQuery.isLoading} error={dashboardTasksQuery.isError} onOpen={openTask}/>
        <MeetingWidget title="Ближайшие встречи" description="Встречи команды на следующие 14 дней" meetings={upcomingMeetings} loading={meetingsQuery.isLoading} error={meetingsQuery.isError} onOpen={openMeeting}/>
        {currentUser?.role === 'admin' && <HelpdeskWidget requests={requestsNeedingAttention} loading={helpdeskQuery.isLoading} error={helpdeskQuery.isError} onOpen={openRequest}/>}
      </div>

      {currentUser?.role === 'admin' && <section className="panel analytics-helpdesk-state">
        <div className="panel-heading"><div><h2>Состояние Helpdesk</h2><p className="muted">Все заявки по текущим статусам</p></div><span>{allRequests.length} всего</span></div>
        {helpdeskQuery.isLoading ? <p className="muted">Загружаем состояние заявок…</p> : helpdeskQuery.isError ? <p className="form-error">Не удалось загрузить состояние заявок.</p> : <div className="helpdesk-state-grid">{Object.entries(HELPDESK_STATUS_LABELS).map(([status, label]) => <div key={status} className="helpdesk-state-item">
          <i style={{ background: HELPDESK_STATUS_COLORS[status] }}/><span>{label}</span><b>{requestCounts[status] ?? 0}</b>
        </div>)}</div>}
      </section>}

      <div className="analytics-insight-grid">
        <section className="panel analytics-flow">
          <div className="panel-heading"><div><h2>Поток задач за период</h2><p className="muted">Сравнение созданных задач и завершённых циклов</p></div><span>{data.created_in_period - data.completed_in_period > 0 ? 'Создано больше' : data.created_in_period - data.completed_in_period < 0 ? 'Завершено больше' : 'Баланс'}</span></div>
          <div className="analytics-flow-row"><span>Создано</span><div className="analytics-flow-track"><i className="flow-created" style={{ width: `${data.created_in_period / Math.max(1, data.created_in_period, data.completed_in_period) * 100}%` }}/></div><b>{data.created_in_period}</b></div>
          <div className="analytics-flow-row"><span>Завершено</span><div className="analytics-flow-track"><i className="flow-completed" style={{ width: `${data.completed_in_period / Math.max(1, data.created_in_period, data.completed_in_period) * 100}%` }}/></div><b>{data.completed_in_period}</b></div>
          <div className="analytics-flow-summary"><div><small>В среднем завершено в день</small><b>{(data.completed_in_period / periodDays).toLocaleString('ru-RU', { maximumFractionDigits: 1 })}</b></div><div><small>Разница создано/завершено</small><b>{data.created_in_period - data.completed_in_period > 0 ? '+' : ''}{data.created_in_period - data.completed_in_period}</b></div></div>
        </section>
        <section className="panel analytics-risk">
          <div className="panel-heading"><div><h2>Контроль сроков</h2><p className="muted">Доля просроченных среди активных задач</p></div><span>{data.open_tasks} активных</span></div>
          <div className="analytics-risk-value"><strong>{data.open_tasks ? Math.round(data.overdue_tasks / data.open_tasks * 100) : 0}%</strong><span>{data.overdue_tasks} из {data.open_tasks} задач</span></div>
          <div className="analytics-risk-track"><i style={{ width: `${data.open_tasks ? Math.min(100, data.overdue_tasks / data.open_tasks * 100) : 0}%` }}/></div>
          <small className="muted">{data.overdue_tasks === 0 ? 'Просроченных задач нет.' : 'Показатель учитывает только активные задачи.'}</small>
        </section>
      </div>
      <TrendChart data={data.trend}/>
      <div className="analytics-grid">
        <Distribution title="Задачи по статусам" values={data.by_status} labels={STATUS_LABELS} colors={STATUS_COLORS}/>
        <Distribution title="Задачи по приоритетам" values={data.by_priority} labels={PRIORITY_LABELS} colors={PRIORITY_COLORS}/>
        <Distribution title="Состояние сроков" values={{ on_time: Math.max(0, data.open_tasks - data.overdue_tasks), overdue: data.overdue_tasks }} labels={{ on_time: 'В срок или без срока', overdue: 'Просрочено' }} colors={{ on_time: '#35B58A', overdue: '#E46D78' }}/>
      </div>
      <section className="analytics-footnote"><Clock3 size={16}/><p>Средняя длительность завершённого цикла: <b>{data.average_cycle_hours.toLocaleString('ru-RU', { maximumFractionDigits: 1 })} ч.</b> Динамика и завершённые циклы относятся к выбранному периоду. Активные задачи, просрочки, встречи и очереди заявок показывают текущее состояние.</p></section>
    </>}
  </div>
}
