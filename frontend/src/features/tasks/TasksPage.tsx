import {AnimatedPresence} from '../../shared/ui/AnimatedPresence'
import {AppSelect} from '../../shared/ui/AppSelect'
import {modalExitDelay} from '../../shared/lib/motion'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { CalendarClock, CalendarDays, ChevronLeft, ChevronRight, CircleAlert, CirclePlay, ClipboardPenLine, FlaskConical, BadgeCheck, CircleX, LayoutGrid, Link2, List, MoreHorizontal, Pencil, Plus, SlidersHorizontal, Users, X, Save } from 'lucide-react'
import { api, getStoredUser } from '../../api'
import { PRIORITY_LABELS, STATUSES, STATUS_LABELS, type HistoryItem, type Priority, type Task, type TaskStatus, type User, type Note } from '../../types'
import {UserAvatar} from '../../shared/ui/UserAvatar'
import { PageHeading } from '../../shared/ui/PageHeading'
import { DatePicker } from '../../shared/ui/DatePicker'
import { FileAttachmentList } from '../../shared/ui/FileAttachmentList'
import { isPreviewableAttachment, openAttachmentBlob } from '../../shared/lib/attachments'
import { priorityClass } from './taskStyles'
import { NotesRichEditor } from '../notes/NotesRichEditor'
import { NoteBody } from '../notes/NotesWindowHost'

const BOARD_STATUSES = STATUSES
const PRIORITY_OPTION_COLORS: Record<Priority,string> = { undefined:'#8290A3', low:'#8290A3', normal:'#4C9BE8', high:'#E4A84F', critical:'#E46D78' }
const ALLOWED_TRANSITIONS: Record<TaskStatus, TaskStatus[]> = {
  planned: ['in_progress', 'not_relevant'],
  in_progress: ['planned', 'reassessment', 'testing', 'not_relevant'],
  reassessment: ['in_progress', 'testing', 'not_relevant'],
  testing: ['in_progress', 'reassessment', 'successful', 'not_relevant'],
  successful: ['in_progress'],
  not_relevant: [],
}

function dateValue(value?: string | null) { return value ? value.slice(0, 10) : '' }
function isOverdue(task: Task) {
  const now = new Date()
  const today = [now.getFullYear(), String(now.getMonth()+1).padStart(2,'0'), String(now.getDate()).padStart(2,'0')].join('-')
  return Boolean(task.planned_due_date && dateValue(task.planned_due_date) < today && !['successful', 'not_relevant'].includes(task.status))
}
function historyEventLabel(value: string) {
  const labels: Record<string, string> = { created: 'Задача создана', updated: 'Изменены данные задачи', status_changed: 'Изменён статус', archived: 'Задача отправлена в архив', unarchived: 'Задача восстановлена из архива', comment_added: 'Добавлен комментарий', comment_edited: 'Изменён комментарий' }
  return labels[value] ?? 'Изменение задачи'
}
function localDateKey(){const d=new Date();return [d.getFullYear(),String(d.getMonth()+1).padStart(2,'0'),String(d.getDate()).padStart(2,'0')].join('-')}
function TaskStatusIcon({status}:{status:TaskStatus}){const icons={planned:CalendarClock,in_progress:CirclePlay,reassessment:ClipboardPenLine,testing:FlaskConical,successful:BadgeCheck,not_relevant:CircleX};const Icon=icons[status];return <Icon size={14} strokeWidth={2.2} className={'calendar-task-status-icon status-'+status} aria-hidden="true"/>}
function TaskDescription({value}:{value:string}) {
  return <div className="task-description-rich"><NoteBody content={value} onOpen={(kind,id)=>{
    if(kind==='note')window.dispatchEvent(new CustomEvent('defitracker:open-note',{detail:{id}}))
    else if(kind==='task')window.dispatchEvent(new CustomEvent('defitracker:open-task',{detail:{id}}))
    else if(kind==='request')window.dispatchEvent(new CustomEvent('defitracker:open-request',{detail:{id}}))
    else window.dispatchEvent(new CustomEvent('defitracker:open-person',{detail:{id}}))
  }}/></div>
}

function displayDate(value?: string | null) {
  if (!value) return 'Без срока'
  const date = new Date(dateValue(value) + 'T00:00:00')
  return Number.isNaN(date.getTime()) ? dateValue(value) : date.toLocaleDateString('ru-RU')
}

function historyDetails(item: HistoryItem) {
  if (item.type === 'created') return 'Задача создана'
  if (item.type === 'comment_added') return 'Добавлен комментарий'
  if (item.type === 'comment_edited') return 'Комментарий отредактирован'
  const labels: Record<string, string> = {
    title: 'Название', description: 'Описание', priority: 'Приоритет', status: 'Статус',
    planned_start_date: 'Плановое начало', planned_due_date: 'Срок выполнения',
    assignee_ids: 'Исполнители', archived: 'Состояние архива',
  }
  const format = (key: string, value: unknown): string => {
    if (value === null || value === undefined || value === '') return 'Не задано'
    if (key === 'status' && typeof value === 'string') return STATUS_LABELS[value as TaskStatus] ?? value
    if (key === 'priority' && typeof value === 'string') return PRIORITY_LABELS[value as Priority] ?? value
    if (key === 'planned_start_date' || key === 'planned_due_date') return typeof value === 'string' ? displayDate(value) : 'Не задано'
    if (key === 'assignee_ids' && Array.isArray(value)) return value.length ? `Назначено: ${value.length}` : 'Не назначено'
    if (key === 'archived' && typeof value === 'boolean') return value ? 'В архиве' : 'Активна'
    if (key === 'description') return 'Описание изменено'
    if (Array.isArray(value)) return `Элементов: ${value.length}`
    return String(value)
  }
  const parse = (raw?: string) => {
    if (!raw) return null
    try { return JSON.parse(raw) as unknown } catch { return raw }
  }
  const oldValue = parse(item.old_value)
  const newValue = parse(item.new_value)
  if (oldValue && newValue && typeof oldValue === 'object' && typeof newValue === 'object' && !Array.isArray(oldValue) && !Array.isArray(newValue)) {
    const before = oldValue as Record<string, unknown>
    const after = newValue as Record<string, unknown>
    const keys = [...new Set([...Object.keys(before), ...Object.keys(after)])]
    const changes = keys.filter(key => JSON.stringify(before[key]) !== JSON.stringify(after[key]))
      .filter(key => labels[key])
      .map(key => `${labels[key]}: ${format(key, before[key])} → ${format(key, after[key])}`)
    if (changes.length) return changes.join(' · ')
  }
  if (item.type === 'status_changed') return [format('status',oldValue),format('status',newValue)].join(' → ')
  if (item.type === 'archived' || item.type === 'unarchived') return historyEventLabel(item.type)
  return 'Данные задачи обновлены'
}

export function TasksPage(p: {
  tasks: Task[]; loading: boolean; error: unknown; onOpen: (task: Task) => void; onCreate: (status?:TaskStatus, assigneeId?:string, startDate?:string) => void
  search: string; setSearch: (value: string) => void; status: string; setStatus: (value: string) => void
  priority: string; setPriority: (value: string) => void
  assignee: string; setAssignee: (value: string) => void; creator: string; setCreator: (value: string) => void
  createdFrom: string; setCreatedFrom: (value: string) => void; createdTo: string; setCreatedTo: (value: string) => void
  overdueOnly: boolean; setOverdueOnly: (value: boolean) => void
  userId: string
  shortcutsEnabled: boolean
}) {
  const [filtersOpen, setFiltersOpen] = useState(false)
  const [shortcutHelpOpen, setShortcutHelpOpen] = useState(false)
  const [dueFrom, setDueFrom] = useState('')
  const [dueTo, setDueTo] = useState('')
  const [sort, setSort] = useState<'newest'|'oldest'|'due'|'priority'|'title'|'updated'>(() => {
    const saved = localStorage.getItem('defitracker.tasks.sort')
    return saved === 'oldest' || saved === 'due' || saved === 'priority' || saved === 'title' || saved === 'updated' ? saved : 'newest'
  })
  const [view, setView] = useState<'board' | 'list' | 'calendar'>(() => { const saved=localStorage.getItem('defitracker.tasks.view'); return saved==='list'||saved==='calendar'?saved:'board' })
  const [calendarMonth,setCalendarMonth]=useState(()=>new Date())
  const [calendarPeriod,setCalendarPeriod]=useState<'day'|'week'|'two_weeks'|'month'|'year'|'custom'>('week')
  const [customFrom,setCustomFrom]=useState(()=>localDateKey())
  const [customTo,setCustomTo]=useState(()=>localDateKey())
  const [todayPulse,setTodayPulse]=useState(false)
  const [hoveredCalendarTask,setHoveredCalendarTask]=useState<string|null>(null)
  const [selectedCalendarDate,setSelectedCalendarDate]=useState(()=>localDateKey())
  const [calendarOverflow,setCalendarOverflow]=useState<{date:string;tasks:Task[];meetings:import('../../types').Meeting[]}|null>(null)
  const [calendarResourceOverflow,setCalendarResourceOverflow]=useState<{person:Pick<User,'id'|'first_name'|'last_name'>;tasks:Task[];meetings:import('../../types').Meeting[]}|null>(null)
  useEffect(()=>{if(!calendarResourceOverflow)return;const previousOverflow=document.body.style.overflow;document.body.style.overflow='hidden';const closeOnEscape=(event:KeyboardEvent)=>{if(event.key==='Escape')setCalendarResourceOverflow(null)};document.addEventListener('keydown',closeOnEscape);return()=>{document.removeEventListener('keydown',closeOnEscape);document.body.style.overflow=previousOverflow}},[calendarResourceOverflow])
  const [columnMenu,setColumnMenu]=useState<{status:TaskStatus;x:number;y:number}|null>(null)
  useEffect(()=>{if(!todayPulse)return;const timer=window.setTimeout(()=>setTodayPulse(false),2700);return()=>window.clearTimeout(timer)},[todayPulse])
  useEffect(()=>{if(!columnMenu)return;const close=()=>setColumnMenu(null);const escape=(event:KeyboardEvent)=>{if(event.key==='Escape')close()};window.addEventListener('click',close);window.addEventListener('keydown',escape);return()=>{window.removeEventListener('click',close);window.removeEventListener('keydown',escape)}},[columnMenu])
  const queryClient=useQueryClient()
  const navigate=useNavigate()
  const meetingsQuery=useQuery({queryKey:['meetings'],queryFn:api.meetings})
  const [draggedTask,setDraggedTask]=useState<string|null>(null)
  const moveTask=useMutation({mutationFn:({id,status,reason}:{id:string;status:TaskStatus;reason?:string})=>api.transition(id,status,reason??''),onSuccess:()=>{queryClient.invalidateQueries({queryKey:['tasks']});queryClient.invalidateQueries({queryKey:['dashboard-tasks']});queryClient.invalidateQueries({queryKey:['dashboard']})},onError:(error:Error)=>setMoveError(error.message || 'Не удалось изменить статус.')})
  const [moveError,setMoveError]=useState('')
  const [pendingReason,setPendingReason]=useState<{id:string;status:TaskStatus;title:string}|null>(null)
  const [transitionReason,setTransitionReason]=useState('')
  const requestMove=(task:Task,status:TaskStatus)=>{if(!ALLOWED_TRANSITIONS[task.status].includes(status)){setMoveError('Для этой задачи такой переход статуса недоступен.');return}if(status==='not_relevant'||task.status==='successful'){setPendingReason({id:task.id,status,title:task.title});setTransitionReason('');return}setMoveError('');moveTask.mutate({id:task.id,status,reason:''})}
  useEffect(()=>{if(!moveError)return;const timer=window.setTimeout(()=>setMoveError(''),4200);return()=>window.clearTimeout(timer)},[moveError])
  const directory = useQuery({ queryKey: ['directory'], queryFn: api.directory })
  const users = directory.data?.items ?? []
  const visibleTasks = useMemo(() => {
    const priorityRank: Record<Priority, number> = { critical: 5, high: 4, normal: 3, low: 2, undefined: 1 }
    const items = p.tasks.filter(task => {
      if (p.assignee && !task.assignee_ids.includes(p.assignee)) return false
      if (p.creator && task.created_by !== p.creator) return false
      const due = dateValue(task.planned_due_date)
      if (dueFrom && (!due || due < dueFrom)) return false
      if (dueTo && (!due || due > dueTo)) return false
      return true
    })
    items.sort((a, b) => {
      if (sort === 'oldest') return a.created_at.localeCompare(b.created_at)
      if (sort === 'due') return (a.planned_due_date || '9999-12-31').localeCompare(b.planned_due_date || '9999-12-31')
      if (sort === 'priority') return priorityRank[b.priority] - priorityRank[a.priority] || b.created_at.localeCompare(a.created_at)
      if (sort === 'title') return a.title.localeCompare(b.title, 'ru')
      if (sort === 'updated') return b.updated_at.localeCompare(a.updated_at)
      return b.created_at.localeCompare(a.created_at)
    })
    return items
  }, [p.tasks, p.assignee, p.creator, dueFrom, dueTo, sort])
  const overdueCount = visibleTasks.filter(isOverdue).length
  const activeCount = visibleTasks.filter(task => !['successful', 'not_relevant'].includes(task.status)).length
  const activeFilters = [p.status, p.priority, p.assignee, p.creator, p.createdFrom, p.createdTo, dueFrom, dueTo, p.overdueOnly ? 'overdue' : ''].filter(Boolean).length
  const setViewMode = (next: 'board' | 'list' | 'calendar') => { setView(next); localStorage.setItem('defitracker.tasks.view', next) }
  const calendarDateKey=(date:Date)=>[date.getFullYear(),String(date.getMonth()+1).padStart(2,'0'),String(date.getDate()).padStart(2,'0')].join('-')
  const calendarAddDays=(date:Date,days:number)=>new Date(date.getFullYear(),date.getMonth(),date.getDate()+days)
  const calendarRange=(()=>{
    const focus=new Date(calendarMonth.getFullYear(),calendarMonth.getMonth(),calendarMonth.getDate())
    let start=focus,end=focus
    if(calendarPeriod==='week'||calendarPeriod==='two_weeks'){
      start=calendarAddDays(focus,-((focus.getDay()+6)%7))
      end=calendarAddDays(start,calendarPeriod==='week'?6:13)
    }else if(calendarPeriod==='month'){
      start=new Date(focus.getFullYear(),focus.getMonth(),1)
      end=new Date(focus.getFullYear(),focus.getMonth()+1,0)
    }else if(calendarPeriod==='year'){
      start=new Date(focus.getFullYear(),0,1)
      end=new Date(focus.getFullYear(),11,31)
    }else if(calendarPeriod==='custom'){
      const parsedStart=new Date(customFrom+'T00:00:00')
      const parsedEnd=new Date(customTo+'T00:00:00')
      start=Number.isNaN(parsedStart.getTime())?focus:parsedStart
      end=Number.isNaN(parsedEnd.getTime())||parsedEnd<start?start:parsedEnd
    }
    const gridStart=calendarPeriod==='day'?start:calendarAddDays(start,-((start.getDay()+6)%7))
    const gridEnd=calendarPeriod==='day'?end:calendarAddDays(end,6-((end.getDay()+6)%7))
    return {start,end,gridStart,gridEnd}
  })()
  const calendarDays:Date[]=[]
  for(let day=new Date(calendarRange.gridStart);day<=calendarRange.gridEnd;day=calendarAddDays(day,1))calendarDays.push(day)
  const calendarTasks=useMemo(()=>visibleTasks.filter(task=>Boolean(task.planned_start_date||task.planned_due_date)),[visibleTasks])
  const calendarTaskStart=(task:Task)=>dateValue(task.planned_start_date)||dateValue(task.planned_due_date)
  const calendarTaskEnd=(task:Task)=>dateValue(task.planned_due_date)||dateValue(task.planned_start_date)
  const calendarRangeStart=calendarDateKey(calendarRange.start)
  const calendarRangeEnd=calendarDateKey(calendarRange.end)
  const calendarHeading=calendarPeriod==='month'?calendarMonth.toLocaleDateString('ru-RU',{month:'long',year:'numeric'}):calendarPeriod==='year'?String(calendarMonth.getFullYear()):calendarPeriod==='day'?calendarMonth.toLocaleDateString('ru-RU',{weekday:'long',day:'numeric',month:'long',year:'numeric'}):calendarDateKey(calendarRange.start).split('-').reverse().join('.')+' — '+calendarDateKey(calendarRange.end).split('-').reverse().join('.')
  function shiftCalendar(direction:number){
    if(calendarPeriod==='custom'){
      const span=Math.max(1,Math.round((calendarRange.end.getTime()-calendarRange.start.getTime())/86400000)+1)
      const nextStart=calendarAddDays(calendarRange.start,direction*span)
      const nextEnd=calendarAddDays(calendarRange.end,direction*span)
      setCustomFrom(calendarDateKey(nextStart));setCustomTo(calendarDateKey(nextEnd));setCalendarMonth(nextStart);return
    }
    setCalendarMonth(value=>{
      if(calendarPeriod==='day')return calendarAddDays(value,direction)
      if(calendarPeriod==='week')return calendarAddDays(value,direction*7)
      if(calendarPeriod==='two_weeks')return calendarAddDays(value,direction*14)
      if(calendarPeriod==='year')return new Date(value.getFullYear()+direction,value.getMonth(),value.getDate())
      return new Date(value.getFullYear(),value.getMonth()+direction,1)
    })
  }
  const setSortMode = (next: typeof sort) => { setSort(next); localStorage.setItem('defitracker.tasks.sort', next) }
  // Локальные сочетания доски не перехватывают ввод текста и отключаются вместе с общей настройкой.
  useEffect(() => {
    const onShortcut = (event: KeyboardEvent) => {
      if (!p.shortcutsEnabled) return
      if (event.key === 'Escape' && shortcutHelpOpen) { event.preventDefault(); setShortcutHelpOpen(false); return }
      if (event.altKey || event.ctrlKey || event.metaKey) return
      const target = event.target as HTMLElement | null
      if (target && (target.isContentEditable || ['INPUT','TEXTAREA','SELECT'].includes(target.tagName))) return
      if (document.querySelector('.task-dialog, .create-dialog')) return
      if (event.key === '?' ) { event.preventDefault(); setShortcutHelpOpen(true); return }
      if (event.key.toLowerCase() === 't') { event.preventDefault(); p.onCreate(); return }
    }
    window.addEventListener('keydown', onShortcut)
    return () => window.removeEventListener('keydown', onShortcut)
  }, [p.onCreate, p.shortcutsEnabled, shortcutHelpOpen])
  const userName = (id: string) => {
    const found = users.find(item => item.id === id)
    return found ? found.first_name + ' ' + found.last_name : 'Неизвестный сотрудник'
  }
  return (
    <div className="page-stack">
      <PageHeading title="Задачи" subtitle="Общий рабочий список команды" action={<button type="button" className="button primary" onClick={()=>p.onCreate('planned')}><Plus size={16} />Создать задачу</button>} />
      <div className="stat-strip">
        <div><small>Найдено задач</small><b>{visibleTasks.length}</b></div>
        <div><small>Активные</small><b>{activeCount}</b></div>
        <div><small>На проверке</small><b>{visibleTasks.filter(task => task.status === 'testing').length}</b></div>
        <div><small>Просрочено</small><b className={overdueCount ? 'stat-danger' : ''}>{overdueCount}</b></div>
      </div>
      <div className="task-toolbar">
        <button type="button" className={filtersOpen ? 'button secondary active-filter' : 'button secondary'} onClick={() => setFiltersOpen(true)}><SlidersHorizontal size={15} />Фильтры {activeFilters > 0 && <span className="filter-count">{activeFilters}</span>}</button>
        <label className="task-sort"><span>Сортировка</span><AppSelect value={sort} onChange={event => setSortMode(event.target.value as typeof sort)}><option value="newest">Сначала новые</option><option value="oldest">Сначала старые</option><option value="due">Ближайший срок</option><option value="priority">По приоритету</option><option value="updated">Недавно изменённые</option><option value="title">По названию</option></AppSelect></label>
        <div className="view-switch" role="group" aria-label="Представление задач">
          <button type="button" className={view === 'board' ? 'button secondary selected-view' : 'button secondary'} onClick={() => setViewMode('board')} title="Канбан-доска"><LayoutGrid size={15} />Доска</button>
          <button type="button" className={view === 'list' ? 'button secondary selected-view' : 'button secondary'} onClick={() => setViewMode('list')} title="Список"><List size={15} />Список</button>
          <button type="button" className={view === 'calendar' ? 'button secondary selected-view' : 'button secondary'} onClick={() => setViewMode('calendar')} title="Календарь"><CalendarDays size={15} />Календарь</button>
        </div>
      </div>
      <div className="task-shortcut-hint">Быстрые клавиши: <kbd>N</kbd> — новая задача, <kbd>/</kbd> — поиск</div>
      <div className="task-quick-filters">
        <button type="button" className={p.assignee === p.userId ? 'quick-filter active' : 'quick-filter'} onClick={() => p.setAssignee(p.assignee === p.userId ? '' : p.userId)}>Мои задачи</button>
        <button type="button" className={p.overdueOnly ? 'quick-filter active' : 'quick-filter'} onClick={() => p.setOverdueOnly(!p.overdueOnly)}>Просроченные</button>
      </div>
      {<AnimatedPresence active={Boolean(filtersOpen)}>{filtersOpen && <div className="modal-backdrop filter-modal-backdrop" onMouseDown={event=>{if(event.target===event.currentTarget)setFiltersOpen(false)}}><section className="filter-modal" role="dialog" aria-modal="true"><header className="dialog-header"><div><div className="eyebrow">НАСТРОЙКА СПИСКА</div><h2>Фильтры задач</h2></div><button type="button" className="icon-btn" onClick={()=>setFiltersOpen(false)} aria-label="Закрыть"><X size={18}/></button></header><div className="task-filter-panel task-filter-extended">
        <label>Статус<AppSelect value={p.status} onChange={event => p.setStatus(event.target.value)}><option value="">Все статусы</option>{STATUSES.map(status => <option key={status} value={status}>{STATUS_LABELS[status]}</option>)}</AppSelect></label>
        <label>Приоритет<AppSelect value={p.priority} onChange={event => p.setPriority(event.target.value)}><option value="">Все приоритеты</option>{Object.entries(PRIORITY_LABELS).map(([value, label]) => <option key={value} value={value} style={{color:PRIORITY_OPTION_COLORS[value as Priority],fontWeight:650}}>{label}</option>)}</AppSelect></label>
        <label>Исполнитель<AppSelect value={p.assignee} onChange={event => p.setAssignee(event.target.value)}><option value="">Все исполнители</option>{users.map(item => <option key={item.id} value={item.id}>{item.first_name} {item.last_name}</option>)}</AppSelect></label>
        <label>Создатель<AppSelect value={p.creator} onChange={event => p.setCreator(event.target.value)}><option value="">Все создатели</option>{users.map(item => <option key={item.id} value={item.id}>{item.first_name} {item.last_name}</option>)}</AppSelect></label>
        <label>Созданы с<DatePicker value={p.createdFrom} max={p.createdTo || undefined} onChange={p.setCreatedFrom} /></label>
        <label>Созданы по<DatePicker value={p.createdTo} min={p.createdFrom || undefined} onChange={p.setCreatedTo} /></label>
        <label>Срок с<DatePicker value={dueFrom} max={dueTo || undefined} onChange={setDueFrom} /></label>
        <label>Срок по<DatePicker value={dueTo} min={dueFrom || undefined} onChange={setDueTo} /></label>
        <label className="overdue-filter"><input type="checkbox" checked={p.overdueOnly} onChange={event => p.setOverdueOnly(event.target.checked)} />Только просроченные</label>
        <button type="button" className="text-button filter-reset" onClick={() => { p.setStatus(''); p.setPriority(''); p.setAssignee(''); p.setCreator(''); p.setCreatedFrom(''); p.setCreatedTo(''); setDueFrom(''); setDueTo(''); p.setOverdueOnly(false) }}>Сбросить фильтры</button>
      </div><footer className="dialog-footer"><button type="button" className="button primary" onClick={()=>setFiltersOpen(false)}>Показать задачи</button></footer></section></div>}</AnimatedPresence>}
      {moveError&&<div className="action-toast action-toast-error" role="alert"><CircleAlert size={16}/><span>{moveError}</span><button type="button" aria-label="Закрыть" onClick={()=>setMoveError('')}><X size={14}/></button></div>}
      {p.loading ? <div className="empty-state">Загружаем задачи…</div> : p.error ? <div className="empty-state error-state">Не удалось загрузить задачи. Обновите страницу.</div> : visibleTasks.length === 0 && view !== 'board' ? <div className="empty-state">По заданным условиям задачи не найдены.</div> : view === 'board' ? (
        <div className="kanban-board task-view-enter">{BOARD_STATUSES.map(status => {
          const items = visibleTasks.filter(task => task.status === status)
          return <section className={'kanban-column'+(draggedTask?' drop-ready':'')} key={status}
            onContextMenu={event=>{event.preventDefault();setColumnMenu({status,x:Math.min(event.clientX,window.innerWidth-240),y:Math.min(event.clientY,window.innerHeight-150)})}}
            onClick={()=>{if(columnMenu)setColumnMenu(null)}}
            onDragOver={event=>{event.preventDefault();event.dataTransfer.dropEffect='move'}}
            onDrop={event=>{event.preventDefault();const id=event.dataTransfer.getData('text/plain')||draggedTask||'';const task=visibleTasks.find(item=>item.id===id);setDraggedTask(null);if(task&&task.status!==status)requestMove(task,status)}}>
            <header><i className={'status-dot status-' + status} /><h2>{STATUS_LABELS[status]}</h2><span className="kanban-count">{items.length}</span></header>
            <div className="kanban-cards">{items.length === 0 ? <div className="column-empty">Перетащите задачу сюда</div> : items.map(task => <TaskCard key={task.id+"-"+task.status} task={task} onClick={() => p.onOpen(task)} onMove={next=>requestMove(task,next)} onDragStart={id=>{setDraggedTask(id)}} />)}</div>
          </section>
        })}{columnMenu&&<div className="column-context-menu" role="menu" style={{left:columnMenu.x,top:columnMenu.y}} onClick={event=>event.stopPropagation()} onContextMenu={event=>event.preventDefault()}><b>{STATUS_LABELS[columnMenu.status]}</b><button type="button" role="menuitem" onClick={()=>{const status=columnMenu.status;setColumnMenu(null);p.onCreate(status)}}><Plus size={14}/>Создать задачу в колонке</button><button type="button" role="menuitem" onClick={()=>{p.setStatus(columnMenu.status);setColumnMenu(null)}}>Показать задачи этого статуса</button></div>}</div>
      ) : view === 'calendar' ? (
        <section className="task-calendar task-view-enter">
          <header className="task-calendar-header"><div className="task-calendar-period-controls"><label>Период<AppSelect value={calendarPeriod} onChange={event=>setCalendarPeriod(event.target.value as typeof calendarPeriod)}><option value="day">День</option><option value="week">Неделя</option><option value="two_weeks">Две недели</option><option value="month">Месяц</option><option value="year">Год</option><option value="custom">Произвольный период</option></AppSelect></label>{calendarPeriod==='custom'&&<><label>С даты<DatePicker value={customFrom} onChange={next=>{setCustomFrom(next);if(next){if(customTo&&next>customTo)setCustomTo(next);setCalendarMonth(new Date(next+'T00:00:00'))}}}/></label><label>По дату<DatePicker min={customFrom} value={customTo} onChange={setCustomTo}/></label></>}</div><div className="task-calendar-navigation"><button type="button" className="icon-btn" onClick={()=>shiftCalendar(-1)} aria-label="Предыдущий период"><ChevronLeft size={18}/></button><h2>{calendarHeading}</h2><button type="button" className="icon-btn" onClick={()=>shiftCalendar(1)} aria-label="Следующий период"><ChevronRight size={18}/></button><button type="button" className="button secondary" onClick={()=>{const now=new Date();setCalendarMonth(now);if(calendarPeriod==='custom'){setCustomFrom(calendarDateKey(now));setCustomTo(calendarDateKey(now))}setTodayPulse(true)}}>Сегодня</button></div></header>
          <div className="task-calendar-legend">{STATUSES.map(status=><span key={status}><i className={"status-dot status-"+status}/>{STATUS_LABELS[status]}</span>)}</div>
          {calendarPeriod==='year'?<div className="task-calendar-year-grid">{Array.from({length:12},(_,monthIndex)=>{const monthStart=new Date(calendarMonth.getFullYear(),monthIndex,1);const offset=(monthStart.getDay()+6)%7;const days=Array.from({length:new Date(calendarMonth.getFullYear(),monthIndex+1,0).getDate()},(_,index)=>new Date(calendarMonth.getFullYear(),monthIndex,index+1));return <section className="task-calendar-year-month" key={monthIndex}><button type="button" className="task-calendar-year-title" onClick={()=>{setCalendarMonth(monthStart);setCalendarPeriod('month')}}>{monthStart.toLocaleDateString('ru-RU',{month:'long'})}</button><div className="task-calendar-year-days">{['П','В','С','Ч','П','С','В'].map((weekday,index)=><span className="task-calendar-year-weekday" key={weekday+index}>{weekday}</span>)}{Array.from({length:offset},(_,index)=><span className="task-calendar-year-empty" key={'empty-'+index}/>)}{days.map(day=>{const key=calendarDateKey(day);const dayTasks=calendarTasks.filter(task=>{const taskStart=calendarTaskStart(task);const taskEnd=calendarTaskEnd(task);return taskStart&&taskEnd&&taskStart<=key&&taskEnd>=key});const due=calendarTasks.filter(task=>dateValue(task.planned_due_date)===key);const dayMeetings=(meetingsQuery.data?.items??[]).filter(meeting=>calendarDateKey(new Date(meeting.starts_at))===key);return <button type="button" key={key} className={'task-calendar-year-day'+(key===localDateKey()?' today':'')} title={key+' · задач: '+dayTasks.length+' · сроков: '+due.length+' · встреч: '+dayMeetings.length} onClick={()=>{setCalendarMonth(day);setCalendarPeriod('day')}}><span>{day.getDate()}</span>{dayTasks.length>0&&<i className="year-task-mark"/>}{due.length>0&&<i className="year-due-mark"/>}{dayMeetings.length>0&&<i className="year-meeting-mark"/>}</button>})}</div></section>})}</div>:calendarPeriod==='day'||calendarPeriod==='week'||calendarPeriod==='two_weeks'?<div className={'task-calendar-timeline calendar-resource-timeline period-'+calendarPeriod}>
            <div className="calendar-resource-header"><div className="calendar-resource-person-heading">Сотрудник</div><div className="calendar-resource-days" style={{gridTemplateColumns:'repeat('+calendarDays.length+',minmax(0,1fr))'}}>{calendarDays.map(day=><div key={calendarDateKey(day)} className={(day.getDay()===0||day.getDay()===6?'is-weekend ':'')+(calendarDateKey(day)===localDateKey()?'is-today':'')}><b>{day.toLocaleDateString('ru-RU',{weekday:'short'})}</b><span>{day.getDate()}</span></div>)}</div></div>
            <div className="calendar-resource-body">{users.filter(person=>!p.assignee||person.id===p.assignee).map(person=>{
              const assigned=calendarTasks.filter(task=>task.assignee_ids.includes(person.id)&&calendarTaskStart(task)<=calendarRangeEnd&&calendarTaskEnd(task)>=calendarRangeStart).sort((a,b)=>calendarTaskStart(a).localeCompare(calendarTaskStart(b))||calendarTaskEnd(b).localeCompare(calendarTaskEnd(a)));
              const meetings=(meetingsQuery.data?.items??[]).filter(meeting=>meeting.internal_participants.some(participant=>participant.user_id===person.id)&&calendarDays.some(day=>calendarDateKey(day)===calendarDateKey(new Date(meeting.starts_at)))).sort((a,b)=>a.starts_at.localeCompare(b.starts_at));
              const combinedItems=[
                ...assigned.map(task=>({type:'task' as const,date:calendarTaskStart(task),task})),
                ...meetings.map(meeting=>({type:'meeting' as const,date:calendarDateKey(new Date(meeting.starts_at)),meeting})),
              ].sort((a,b)=>a.date.localeCompare(b.date)||(a.type===b.type?0:a.type==='meeting'?-1:1));
              const visibleItems=combinedItems.slice(0,3);
              const visibleAssigned=visibleItems.flatMap(item=>item.type==='task'?[item.task]:[]);
              const visibleMeetings=visibleItems.flatMap(item=>item.type==='meeting'?[item.meeting]:[]);
              const laneEnds:string[]=[];const packed=visibleAssigned.map(task=>{const from=calendarTaskStart(task)<calendarRangeStart?calendarRangeStart:calendarTaskStart(task);const to=calendarTaskEnd(task)>calendarRangeEnd?calendarRangeEnd:calendarTaskEnd(task);let lane=laneEnds.findIndex(end=>end<from);if(lane<0)lane=laneEnds.length;laneEnds[lane]=to;const first=calendarDays.findIndex(day=>calendarDateKey(day)===from);const last=calendarDays.findIndex(day=>calendarDateKey(day)===to);return {task,lane,first,last}});
              const hiddenCount=combinedItems.length-visibleItems.length;
              return <section className="calendar-resource-row" key={person.id}>
                <header className="calendar-resource-person"><UserAvatar user={person} small/><span><b>{person.first_name} {person.last_name}</b><small>{assigned.length} задач · {meetings.length} встреч</small></span></header>
                <div className="calendar-resource-lanes" style={{gridTemplateColumns:'repeat('+calendarDays.length+',minmax(0,1fr))',gridTemplateRows:'repeat('+Math.max(1,laneEnds.length)+' ,34px)'}}>
                  {calendarDays.map((day,index)=><button type="button" key={calendarDateKey(day)} className={'calendar-resource-cell'+((day.getDay()===0||day.getDay()===6)?' is-weekend':'')} style={{gridColumn:index+1,gridRow:'1 / -1'}} aria-label={'Создать задачу для '+person.first_name+' '+person.last_name+' на '+calendarDateKey(day)} onClick={()=>p.onCreate('planned',person.id,calendarDateKey(day))}/> )}
                  {packed.map(({task,lane,first,last})=><button type="button" key={task.id} className={'calendar-resource-task status-label-'+task.status} style={{gridColumn:(first+1)+' / '+(last+2),gridRow:lane+1}} title={task.title+' · '+STATUS_LABELS[task.status]} onClick={()=>p.onOpen(task)}><TaskStatusIcon status={task.status}/>{task.title}</button>)}
                </div>
                {visibleMeetings.length>0&&<div className="calendar-resource-meetings" style={{gridTemplateColumns:'repeat('+calendarDays.length+',minmax(0,1fr))'}}>{visibleMeetings.map(meeting=>{const dayIndex=calendarDays.findIndex(day=>calendarDateKey(day)===calendarDateKey(new Date(meeting.starts_at)));return <button type="button" key={meeting.id} style={{gridColumn:dayIndex+1}} onClick={()=>navigate('/meetings?meeting='+encodeURIComponent(meeting.id))} ><CalendarClock size={11}/><time>{new Date(meeting.starts_at).toLocaleTimeString('ru-RU',{hour:'2-digit',minute:'2-digit'})}</time><span>{meeting.is_participant?meeting.title:'Встреча'}</span></button>})}</div>}{hiddenCount>0&&<button type="button" className="calendar-resource-more task-calendar-more" onClick={()=>setCalendarResourceOverflow({person,tasks:assigned,meetings})}>Ещё ({hiddenCount})</button>}
              </section>
            })}</div>
          </div> : <div className="task-calendar-month-split"><div className="task-calendar-month-main"><div className="task-calendar-month-weekdays">{['Пн','Вт','Ср','Чт','Пт','Сб','Вс'].map((day,index)=><span key={day} className={index>4?'is-weekend':''}>{day}</span>)}</div><div className="task-calendar-month-weeks">{Array.from({length:Math.ceil(calendarDays.length/7)},(_,weekIndex)=>{const days=calendarDays.slice(weekIndex*7,weekIndex*7+7);const weekStart=calendarDateKey(days[0]);const weekEnd=calendarDateKey(days[days.length-1]);const weekTasks=calendarTasks.filter(task=>calendarTaskStart(task)<=weekEnd&&calendarTaskEnd(task)>=weekStart).sort((a,b)=>calendarTaskStart(a).localeCompare(calendarTaskStart(b))||calendarTaskEnd(b).localeCompare(calendarTaskEnd(a)));const laneEnds:string[]=[];const segments=weekTasks.map(task=>{const from=calendarTaskStart(task)<weekStart?weekStart:calendarTaskStart(task);const to=calendarTaskEnd(task)>weekEnd?weekEnd:calendarTaskEnd(task);let lane=laneEnds.findIndex(end=>end<from);if(lane<0)lane=laneEnds.length;laneEnds[lane]=to;return {task,from,to,lane,first:days.findIndex(day=>calendarDateKey(day)===from),last:days.findIndex(day=>calendarDateKey(day)===to)}});return <section className="task-calendar-month-week" key={weekStart}><div className="task-calendar-month-day-grid">{days.map(day=>{const key=calendarDateKey(day);return <button type="button" key={key} className={'task-calendar-month-day'+(key===selectedCalendarDate?' is-selected':'')+(key===localDateKey()?' is-today':'')+((day.getDay()===0||day.getDay()===6)?' is-weekend':'')+(key<calendarRangeStart||key>calendarRangeEnd?' is-outside':'')} onClick={()=>setSelectedCalendarDate(key)}><span>{day.getDate()}</span><small>{calendarTasks.filter(task=>calendarTaskStart(task)<=key&&calendarTaskEnd(task)>=key).length||''}</small>{(meetingsQuery.data?.items??[]).some(meeting=>calendarDateKey(new Date(meeting.starts_at))===key)&&<CalendarClock size={11} className="calendar-day-meeting-indicator" aria-label="Есть встреча"/>}</button>})}</div><div className="task-calendar-month-bars" style={{gridTemplateRows:'repeat('+Math.min(3,Math.max(1,laneEnds.length))+' ,25px)'}}>{segments.filter(item=>item.lane<3).map(({task,lane,first,last})=>{const continuesBefore=calendarTaskStart(task)<weekStart;const continuesAfter=calendarTaskEnd(task)>weekEnd;const status=task.status;return <button type="button" key={task.id} className={'task-calendar-month-bar status-label-'+status+(continuesBefore?' continues-before':' segment-start')+(continuesAfter?' continues-after':' segment-end')+(hoveredCalendarTask===task.id?' is-task-hovered':'')} style={{gridColumn:(first+1)+' / '+(last+2),gridRow:lane+1}} title={task.title+' · '+STATUS_LABELS[status]} onMouseEnter={()=>setHoveredCalendarTask(task.id)} onMouseLeave={()=>setHoveredCalendarTask(null)} onClick={()=>p.onOpen(task)}>{continuesBefore?'→ ':''}<TaskStatusIcon status={task.status}/>{task.title}</button>})}</div>{days.map(day=>{const key=calendarDateKey(day);const dayTasks=calendarTasks.filter(task=>calendarTaskStart(task)<=key&&calendarTaskEnd(task)>=key);const dayMeetings=(meetingsQuery.data?.items??[]).filter(meeting=>calendarDateKey(new Date(meeting.starts_at))===key).sort((a,b)=>a.starts_at.localeCompare(b.starts_at));const overflowTasks=dayTasks.slice(3);const overflowMeetings=dayMeetings.slice(Math.max(0,3-dayTasks.length));return (overflowTasks.length>0||overflowMeetings.length>0)?<button type="button" key={'overflow-'+key} className="task-calendar-month-overflow task-calendar-more" style={{gridColumn:(days.findIndex(d=>calendarDateKey(d)===key)+1)}} onClick={()=>setCalendarOverflow({date:key,tasks:overflowTasks,meetings:overflowMeetings})}>+{overflowTasks.length+overflowMeetings.length} ещё</button>:null})}</section>})}</div></div><aside className="task-calendar-agenda"><header><div><span className="eyebrow">ПОВЕСТКА ДНЯ</span><h3>{new Date(selectedCalendarDate+'T00:00:00').toLocaleDateString('ru-RU',{weekday:'long',day:'numeric',month:'long'})}</h3></div><div className="task-calendar-agenda-actions"><button type="button" className="button secondary small" onClick={()=>p.onCreate('planned',undefined,selectedCalendarDate)}><Plus size={13}/>Задача</button><button type="button" className="button secondary small" onClick={()=>{setCalendarMonth(new Date(selectedCalendarDate+'T00:00:00'));setCalendarPeriod('day')}}>Открыть день</button></div></header>{(()=>{const selectedMeetings=(meetingsQuery.data?.items??[]).filter(meeting=>calendarDateKey(new Date(meeting.starts_at))===selectedCalendarDate).sort((a,b)=>a.starts_at.localeCompare(b.starts_at));const selectedTasks=calendarTasks.filter(task=>calendarTaskStart(task)<=selectedCalendarDate&&calendarTaskEnd(task)>=selectedCalendarDate);return <>{selectedMeetings.length>0&&<section className="task-calendar-agenda-section"><h4>Встречи <span>{selectedMeetings.length}</span></h4>{selectedMeetings.map(meeting=><button type="button" className="task-calendar-agenda-meeting" key={meeting.id} onClick={()=>navigate('/meetings?meeting='+encodeURIComponent(meeting.id))}><time>{new Date(meeting.starts_at).toLocaleTimeString('ru-RU',{hour:'2-digit',minute:'2-digit'})}</time><span><b><CalendarClock size={12}/>{meeting.is_participant?meeting.title:'Встреча'}</b><small>{meeting.internal_participants.map(participant=>userName(participant.user_id)).join(', ')}</small></span></button>)}</section>}{selectedTasks.length>0&&<section className="task-calendar-agenda-section"><h4>Задачи <span>{selectedTasks.length}</span></h4>{selectedTasks.map(task=><button type="button" className="task-calendar-agenda-task" key={task.id} onClick={()=>p.onOpen(task)}><b><TaskStatusIcon status={task.status}/>{task.title}</b><small><span className={'list-status status-label-'+task.status}>{STATUS_LABELS[task.status]}</span> · {task.assignee_ids.map(userName).join(', ')||'Не назначено'} · срок {displayDate(task.planned_due_date)}</small></button>)}</section>}{selectedMeetings.length===0&&selectedTasks.length===0&&<p className="task-calendar-agenda-empty">На этот день записей нет.</p>}</>})()}</aside></div>}
          <p className="task-calendar-hint">Полосы показывают плановые интервалы задач. Встречи отображаются отдельно по времени начала. Нажмите на свободную ячейку сотрудника, чтобы создать задачу с выбранными исполнителем и датой.</p>
        </section>
      ) : (
        <div className="task-list-wrap task-view-enter"><table className="task-list-table">
          <thead><tr><th>Задача</th><th>Статус</th><th>Приоритет</th><th>Исполнители</th><th>Создатель</th><th>Создана</th><th>Изменена</th><th>Срок</th></tr></thead>
          <tbody>{visibleTasks.map(task => <tr key={task.id} onClick={() => p.onOpen(task)} tabIndex={0} onKeyDown={event => { if (event.key === 'Enter' || event.key === ' ') { event.preventDefault(); p.onOpen(task) } }}>
            <td><div className="list-task-title"><b>{task.title}</b><small>#{task.id.slice(0, 8).toUpperCase()}</small></div></td>
            <td><span className={'list-status status-label-' + task.status}>{STATUS_LABELS[task.status]}</span></td>
            <td><span className={'priority ' + priorityClass[task.priority]}><i />{PRIORITY_LABELS[task.priority]}</span></td>
            <td>{task.assignee_ids.length ? task.assignee_ids.map(userName).join(', ') : 'Не назначено'}</td>
            <td>{userName(task.created_by)}</td>
            <td>{displayDate(task.created_at)}</td>
            <td>{displayDate(task.updated_at)}</td>
            <td><span className={isOverdue(task) ? 'due overdue' : 'due'}>{isOverdue(task) && <CircleAlert size={12} />}{displayDate(task.planned_due_date)}</span></td>
          </tr>)}</tbody>
        </table></div>
      )}
      {<AnimatedPresence active={Boolean(calendarOverflow)}>{calendarOverflow&&<div className="modal-backdrop" onMouseDown={event=>{if(event.target===event.currentTarget)setCalendarOverflow(null)}}><section className="filter-modal calendar-overflow-dialog" role="dialog" aria-modal="true" aria-label="Все записи за день"><header className="dialog-header"><div><div className="eyebrow">{calendarOverflow.date}</div><h2>Остальные записи за день</h2></div><button type="button" className="icon-btn" onClick={()=>setCalendarOverflow(null)} aria-label="Закрыть"><X size={17}/></button></header>{calendarOverflow.tasks.map(task=><button type="button" className={'dashboard-work-row status-label-'+task.status} key={task.id} onClick={()=>{setCalendarOverflow(null);p.onOpen(task)}}><span><b><TaskStatusIcon status={task.status}/>{task.title}</b><small>{STATUS_LABELS[task.status]} · {PRIORITY_LABELS[task.priority]}</small></span></button>)}{calendarOverflow.meetings.map(meeting=><button type="button" className="dashboard-work-row" key={meeting.id} onClick={()=>{setCalendarOverflow(null);navigate('/meetings?meeting='+encodeURIComponent(meeting.id))}}><span><b><CalendarClock size={13}/>{meeting.is_participant?meeting.title:'Встреча'}</b><small>{new Date(meeting.starts_at).toLocaleTimeString('ru-RU',{hour:'2-digit',minute:'2-digit'})}</small></span></button>)}</section></div>}</AnimatedPresence>}
      {createPortal(<AnimatedPresence active={Boolean(calendarResourceOverflow)}>{calendarResourceOverflow&&<div className="modal-backdrop dashboard-widget-backdrop" onMouseDown={event=>{if(event.target===event.currentTarget)setCalendarResourceOverflow(null)}}><section className="filter-modal dashboard-widget-dialog calendar-resource-dialog" role="dialog" aria-modal="true" aria-labelledby="calendar-resource-dialog-title"><header className="dialog-header"><div><div className="eyebrow">КАЛЕНДАРЬ СОТРУДНИКА</div><h2 id="calendar-resource-dialog-title">{calendarResourceOverflow.person.first_name} {calendarResourceOverflow.person.last_name}</h2></div><button type="button" className="icon-btn" onClick={()=>setCalendarResourceOverflow(null)} aria-label="Закрыть"><X size={17}/></button></header><div className="dashboard-widget-dialog-content">{calendarResourceOverflow.tasks.map(task=><button type="button" className={'dashboard-work-row status-label-'+task.status} key={task.id} onClick={()=>{setCalendarResourceOverflow(null);p.onOpen(task)}}><span><b><TaskStatusIcon status={task.status}/>{task.title}</b><small>{STATUS_LABELS[task.status]} · {PRIORITY_LABELS[task.priority]} · {calendarTaskStart(task)} — {calendarTaskEnd(task)}</small></span></button>)}{calendarResourceOverflow.meetings.map(meeting=><button type="button" className="dashboard-work-row" key={meeting.id} onClick={()=>{setCalendarResourceOverflow(null);navigate('/meetings?meeting='+encodeURIComponent(meeting.id))}}><span><b><CalendarClock size={13}/>{meeting.is_participant?meeting.title:'Встреча'}</b><small>{new Date(meeting.starts_at).toLocaleString('ru-RU',{dateStyle:'short',timeStyle:'short'})} — {new Date(meeting.ends_at).toLocaleTimeString('ru-RU',{hour:'2-digit',minute:'2-digit'})}</small></span></button>)}</div></section></div>}</AnimatedPresence>,document.body)}
      {<AnimatedPresence active={Boolean(pendingReason)}>{pendingReason&&<div className="modal-backdrop" onMouseDown={event=>{if(event.target===event.currentTarget)setPendingReason(null)}}><section className="filter-modal" role="dialog" aria-modal="true" aria-labelledby="task-transition-title"><header className="dialog-header"><div><div className="eyebrow">ИЗМЕНЕНИЕ СТАТУСА</div><h2 id="task-transition-title">{pendingReason.status==='not_relevant'?'Почему задача неактуальна?':'Укажите причину изменения статуса'}</h2></div><button type="button" className="icon-btn" onClick={()=>setPendingReason(null)} aria-label="Закрыть"><X size={17}/></button></header><p className="muted">{pendingReason.title}</p><label>Причина<textarea autoFocus rows={4} maxLength={5000} value={transitionReason} onChange={event=>setTransitionReason(event.target.value)} placeholder="Опишите причину…"/></label><div className="dialog-footer"><button type="button" className="button secondary" onClick={()=>setPendingReason(null)}>Отмена</button><button type="button" className="button primary" disabled={!transitionReason.trim()||moveTask.isPending} onClick={()=>{setMoveError('');moveTask.mutate({id:pendingReason.id,status:pendingReason.status,reason:transitionReason.trim()});setPendingReason(null)}}>Подтвердить</button></div></section></div>}</AnimatedPresence>}
      {<AnimatedPresence active={Boolean(shortcutHelpOpen)}>{shortcutHelpOpen && <div className="modal-backdrop shortcut-help-backdrop" onMouseDown={event => { if (event.target === event.currentTarget) setShortcutHelpOpen(false) }}>
        <section className="shortcut-help-dialog" role="dialog" aria-modal="true" aria-labelledby="shortcut-help-title">
          <header className="dialog-header"><div><div className="eyebrow">БЫСТРЫЕ ДЕЙСТВИЯ</div><h2 id="shortcut-help-title">Горячие клавиши</h2></div><button type="button" className="icon-btn" onClick={() => setShortcutHelpOpen(false)} aria-label="Закрыть"><X/></button></header>
          <div className="shortcut-help-list">
            <div className="shortcut-help-row"><span>Создать задачу</span><kbd>T</kbd></div>
            <div className="shortcut-help-row"><span>Открыть глобальный поиск</span><kbd>Ctrl</kbd><kbd>K</kbd></div>
            <div className="shortcut-help-row"><span>Показать эту справку</span><kbd>?</kbd></div>
            <div className="shortcut-help-row"><span>Закрыть карточку или окно</span><kbd>Esc</kbd></div>
            <div className="shortcut-help-note">В карточке задачи: <kbd>E</kbd> — редактировать, <kbd>M</kbd> — перейти к комментарию, <kbd>Ctrl</kbd> + <kbd>Enter</kbd> — сохранить изменения или отправить комментарий.</div>
            <p className="muted">Сочетания не срабатывают, пока курсор находится в поле ввода. На мобильном устройстве используйте кнопки интерфейса.</p>
          </div>
        </section>
      </div>}</AnimatedPresence>}
    </div>
  )
}
export function TaskCard({ task, onClick, onDragStart, onMove }: { task: Task; onClick: () => void; onDragStart?: (id:string)=>void; onMove?:(status:TaskStatus)=>void }) {
  const overdue = isOverdue(task)
  const [menuOpen, setMenuOpen] = useState(false)
  const [copied, setCopied] = useState(false)
  const menuRef = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!menuOpen) return
    const closeOnOutsideClick = (event: MouseEvent) => { if (!menuRef.current?.contains(event.target as Node)) setMenuOpen(false) }
    const closeOnEscape = (event: KeyboardEvent) => { if (event.key === 'Escape') setMenuOpen(false) }
    document.addEventListener('mousedown', closeOnOutsideClick)
    document.addEventListener('keydown', closeOnEscape)
    return () => { document.removeEventListener('mousedown', closeOnOutsideClick); document.removeEventListener('keydown', closeOnEscape) }
  }, [menuOpen])
  const copyId = async () => {
    try {
      // На обычном HTTP в локальной сети Clipboard API может быть недоступен — используем резервный способ.
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(task.id)
      } else {
        const temporaryInput = document.createElement('textarea')
        temporaryInput.value = task.id
        temporaryInput.setAttribute('readonly', '')
        temporaryInput.style.position = 'fixed'
        temporaryInput.style.opacity = '0'
        document.body.appendChild(temporaryInput)
        temporaryInput.select()
        const copiedSuccessfully = document.execCommand('copy')
        temporaryInput.remove()
        if (!copiedSuccessfully) throw new Error('Не удалось скопировать номер задачи')
      }
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1400)
    } catch {
      setMenuOpen(false)
    }
  }
  return <div ref={menuRef} className="task-card-shell" draggable={Boolean(onDragStart)} onDragStart={event=>{if(onDragStart){event.dataTransfer.effectAllowed='move';event.dataTransfer.setData('text/plain',task.id);onDragStart(task.id)}}} onDragEnd={()=>onDragStart?.('')} onContextMenu={event => { event.preventDefault(); event.stopPropagation(); setMenuOpen(true) }}>
    <div role="button" tabIndex={0} className="task-card" onClick={onClick} onKeyDown={event=>{if(event.target!==event.currentTarget)return;if(event.key==="Enter"||event.key===" "){event.preventDefault();onClick()}}}>
      <div className="task-card-top"><span className="task-id">#{task.id.slice(0, 8).toUpperCase()}</span><span className={'priority ' + priorityClass[task.priority]}><i />{PRIORITY_LABELS[task.priority]}</span></div>
      <strong>{task.title}</strong>
      {task.description && <div className="task-card-description"><TaskDescription value={task.description}/></div>}
      <div className="task-card-meta">
        <span><Users size={12} />{task.assignee_ids.length ? task.assignee_ids.length + ' исполн.' : 'Не назначено'}</span>
        <span className={overdue ? 'due overdue' : 'due'}>{overdue && <CircleAlert size={12} />}{displayDate(task.planned_due_date)}</span>
      </div>
    </div>
    <button type="button" className="task-card-menu-trigger" aria-label="Действия с задачей" aria-expanded={menuOpen} onClick={() => setMenuOpen(value => !value)}><MoreHorizontal size={16}/></button>
    {menuOpen && <div className="task-context-menu" role="menu">
      <button type="button" role="menuitem" onClick={() => { setMenuOpen(false); onClick() }}>Открыть карточку</button>
      {ALLOWED_TRANSITIONS[task.status].map(status=><button type="button" role="menuitem" key={status} onClick={()=>{setMenuOpen(false);onMove?.(status)}}>Перенести: {STATUS_LABELS[status]}</button>)}
      <button type="button" role="menuitem" onClick={copyId}>{copied?'Номер скопирован':'Копировать номер'}</button><div className="task-context-shortcuts">Если включены:<br/>T — создать задачу<br/>Ctrl + K — глобальный поиск<br/>E — редактировать при наличии прав</div>
    </div>}
  </div>
}

function AssigneePicker({ selected, users, onChange }: {
  selected: string[]; users: Array<Pick<User, 'id' | 'first_name' | 'last_name' | 'role' | 'avatar_path' | 'availability'>>; onChange: (ids: string[]) => void
}) {
  return <div className="assignee-picker">
    {users.map(user => {
      const checked = selected.includes(user.id)
      return <label className="assignee-option" key={user.id}>
        <input type="checkbox" checked={checked} onChange={() => onChange(checked ? selected.filter(id => id !== user.id) : [...selected, user.id])} />
        <UserAvatar user={user} small/>
        <span>{user.first_name} {user.last_name}</span>
        {user.role === 'admin' && <small>Администратор</small>}
      </label>
    })}
    {users.length === 0 && <span className="muted">Список сотрудников недоступен.</span>}
  </div>
}

export function TaskDialog({ task, user, onClose, onChanged, shortcutsEnabled }: { task: Task; user: User; onClose: () => void; onChanged: () => void; shortcutsEnabled: boolean }) {
  const queryClient = useQueryClient()
  const [closing,setClosing]=useState(false)
  const requestClose=useCallback(()=>{if(closing)return;setClosing(true);window.setTimeout(onClose,modalExitDelay())},[closing,onClose])
  const [currentTask, setCurrentTask] = useState(task)
  const [comment, setComment] = useState('')
  const [reason, setReason] = useState('')
  const [pendingStatus, setPendingStatus] = useState<TaskStatus | null>(null)
  const [editing, setEditing] = useState(false)
  const [draftTitle, setDraftTitle] = useState(task.title)
  const [draftDescription, setDraftDescription] = useState(task.description)
  const [draftPriority, setDraftPriority] = useState<Priority>(task.priority)
  const [draftStart, setDraftStart] = useState(dateValue(task.planned_start_date))
  const [draftDue, setDraftDue] = useState(dateValue(task.planned_due_date))
  const [draftAssignees, setDraftAssignees] = useState<string[]>(task.assignee_ids)
  const [draftHelpdeskRequestIDs,setDraftHelpdeskRequestIDs]=useState<string[]>([])
  const [draftRequestSearch,setDraftRequestSearch]=useState('')
  const [noteToInsert,setNoteToInsert]=useState('')
  const [formError, setFormError] = useState('')
  const [attachmentError,setAttachmentError]=useState('')
  const [editingCommentId, setEditingCommentId] = useState<string | null>(null)
  const [editingCommentText, setEditingCommentText] = useState('')
  const [archiveConfirm,setArchiveConfirm]=useState(false)
  const [archiveReady,setArchiveReady]=useState(false)

  useEffect(()=>{if(!archiveConfirm){setArchiveReady(false);return}const timer=window.setTimeout(()=>setArchiveReady(true),3000);return()=>window.clearTimeout(timer)},[archiveConfirm])

  useEffect(()=>{
    const onNoteCreated=(event:Event)=>{
      if(!editing)return
      const detail=(event as CustomEvent<{id:string;title:string}>).detail
      if(!detail?.id)return
      const safeTitle=(detail.title||'Новая заметка').replaceAll('\\\\',' ').replaceAll(']',' ').replaceAll('|',' ').trim()
      const token='[[note:'+detail.id+'|'+safeTitle+']]'
      setDraftDescription(value=>(value&&!value.endsWith('\\n')?'\\n':'')+token)
    }
    window.addEventListener('defitracker:note-created',onNoteCreated)
    return()=>window.removeEventListener('defitracker:note-created',onNoteCreated)
  },[editing])

  useEffect(() => {
    const previousOverflow = document.body.style.overflow
    const handleKeyDown = (event: KeyboardEvent) => {
      if (document.querySelector('.global-search-dialog')) return
      if (event.key === 'Escape') { requestClose(); return }
      const target = event.target as HTMLElement | null
      const typing = Boolean(target && (target.isContentEditable || ['INPUT','TEXTAREA','SELECT'].includes(target.tagName)))
      if (shortcutsEnabled && !typing && !event.ctrlKey && !event.metaKey && !event.altKey && event.key.toLowerCase() === 'e' && (user.role === 'admin' || currentTask.created_by === user.id)) { event.preventDefault(); setEditing(value => !value); return }
      if (shortcutsEnabled && !typing && !event.ctrlKey && !event.metaKey && !event.altKey && event.key.toLowerCase() === 'm') { event.preventDefault(); document.querySelector<HTMLTextAreaElement>('.comment-composer textarea')?.focus(); return }
      if (shortcutsEnabled && (event.ctrlKey || event.metaKey) && event.key === 'Enter') {
        event.preventDefault()
        if (editing) document.querySelector<HTMLButtonElement>('.edit-task-form .button.primary')?.click()
        else if (comment.trim()) document.querySelector<HTMLButtonElement>('.comment-composer .button.primary')?.click()
      }
    }
    document.body.style.overflow = 'hidden'
    document.addEventListener('keydown', handleKeyDown)
    return () => { document.body.style.overflow = previousOverflow; document.removeEventListener('keydown', handleKeyDown) }
  }, [requestClose, editing, user.role, currentTask.created_by, user.id, shortcutsEnabled, comment])

  const directory = useQuery({ queryKey: ['directory'], queryFn: api.directory })
  const history = useQuery({ queryKey: ['history', currentTask.id], queryFn: () => api.history(currentTask.id) })
  const comments = useQuery({ queryKey: ['comments', currentTask.id], queryFn: () => api.comments(currentTask.id) })
  const taskAttachments=useQuery({queryKey:['task-attachments',currentTask.id],queryFn:()=>api.taskAttachments(currentTask.id)})
  const helpdeskLinks = useQuery({ queryKey: ['task-helpdesk', currentTask.id], queryFn: () => api.taskHelpdeskRequests(currentTask.id), enabled:user.role==='admin' })
  const notes = useQuery({queryKey:['notes'],queryFn:api.notes,enabled:editing})
  const helpdeskRequests = useQuery({queryKey:['helpdesk','requests'],queryFn:api.helpdeskRequests,enabled:user.role==='admin'&&editing})
  const existingRequestIDs=new Set((helpdeskLinks.data?.items??[]).map(item=>item.id))
  const eligibleHelpdeskRequests=(helpdeskRequests.data?.items??[]).filter(q=>['new','under_review','deferred','accepted'].includes(q.status)&&!existingRequestIDs.has(q.id)&&(q.title+' '+q.last_name+' '+q.first_name+' '+q.department).toLocaleLowerCase('ru-RU').includes(draftRequestSearch.toLocaleLowerCase('ru-RU')))
  const usersById = new Map((directory.data?.items ?? []).map(item => [item.id, item]))
  const canEdit = user.role === 'admin' || currentTask.created_by === user.id
  const canTransition = user.role === 'admin' || currentTask.assignee_ids.includes(user.id)
  const nextStatuses = ALLOWED_TRANSITIONS[currentTask.status]

  const transition = useMutation({
    mutationFn: ({ status, transitionReason }: { status: TaskStatus; transitionReason: string }) => api.transition(currentTask.id, status, transitionReason),
    onSuccess: updated => {
      setCurrentTask(updated); setPendingStatus(null); setReason('')
      queryClient.invalidateQueries({ queryKey: ['history', currentTask.id] }); onChanged()
    },
  })
  const unlinkHelpdeskRequest = useMutation({
    mutationFn:(requestId:string)=>api.unlinkHelpdeskTask(requestId,currentTask.id),
    onSuccess:()=>{
      queryClient.invalidateQueries({queryKey:['task-helpdesk',currentTask.id]})
      queryClient.invalidateQueries({queryKey:['helpdesk','requests']})
    },
  })
  const update = useMutation({
    mutationFn: async () => {
      const updated=await api.updateTask(currentTask.id, {
        title: draftTitle.trim(), description: draftDescription, priority: draftPriority,
        planned_start_date: draftStart, planned_due_date: draftDue,
        add_assignee_ids: draftAssignees.filter(id => !currentTask.assignee_ids.includes(id)),
        remove_assignee_ids: currentTask.assignee_ids.filter(id => !draftAssignees.includes(id)),
        add_helpdesk_request_ids: draftHelpdeskRequestIDs,
      })
      return updated
    },
    onSuccess: updated => { setCurrentTask(updated); setEditing(false); setFormError(''); queryClient.invalidateQueries({queryKey:['history',currentTask.id]}); queryClient.invalidateQueries({queryKey:['task-helpdesk',currentTask.id]}); queryClient.invalidateQueries({queryKey:['helpdesk','requests']}); onChanged() },
  })
  const addComment = useMutation({
    mutationFn: () => api.addComment(currentTask.id, comment.trim()),
    onSuccess: () => { setComment(''); queryClient.invalidateQueries({ queryKey: ['comments', currentTask.id] }); queryClient.invalidateQueries({queryKey:['history',currentTask.id]}) },
  })
  const editComment = useMutation({
    mutationFn: () => api.editComment(editingCommentId!, editingCommentText.trim()),
    onSuccess: () => {
      setEditingCommentId(null); setEditingCommentText('')
      queryClient.invalidateQueries({ queryKey: ['comments', currentTask.id] }); queryClient.invalidateQueries({queryKey:['history',currentTask.id]})
    },
  })
  const archive = useMutation({ mutationFn: () => api.archive(currentTask.id, true), onSuccess: () => { onChanged(); requestClose() } })
  const unarchive = useMutation({ mutationFn: () => api.archive(currentTask.id, false), onSuccess: () => { onChanged(); requestClose() } })
  const priorityUpdate=useMutation({mutationFn:(priority:Priority)=>api.updateTask(currentTask.id,{priority}),onSuccess:updated=>{setCurrentTask(updated);queryClient.invalidateQueries({queryKey:['history',currentTask.id]});onChanged()}})

  async function addTaskAttachments(files:File[]) {
    let failed=0
    for(const file of files){try{await api.uploadTaskAttachment(currentTask.id,file)}catch{failed++}}
    await queryClient.invalidateQueries({queryKey:['task-attachments',currentTask.id]})
    setAttachmentError(failed?'Не удалось загрузить часть файлов. Проверьте размер и повторите добавление.':'')
  }
  async function openTaskAttachment(item:{id:string;name:string;media_type:string}) {
    const popup=isPreviewableAttachment(item.media_type)?window.open('about:blank','_blank'):null
    try {
      const blob=await api.downloadTaskAttachment(currentTask.id,item.id)
      openAttachmentBlob(blob,item.name,item.media_type,popup)
    }catch{popup?.close();setAttachmentError('Не удалось открыть вложение.')}
  }
  async function removeTaskAttachment(item:{id:string}) {
    try{await api.deleteTaskAttachment(currentTask.id,item.id);await queryClient.invalidateQueries({queryKey:['task-attachments',currentTask.id]});setAttachmentError('')}
    catch{setAttachmentError('Не удалось удалить вложение.')}
  }

  function beginEditing() {
    setDraftTitle(currentTask.title); setDraftDescription(currentTask.description); setDraftPriority(currentTask.priority)
    setDraftStart(dateValue(currentTask.planned_start_date)); setDraftDue(dateValue(currentTask.planned_due_date))
    setDraftAssignees(currentTask.assignee_ids); setDraftHelpdeskRequestIDs([]); setDraftRequestSearch(''); setFormError(''); setEditing(true)
  }
  function saveChanges() {
    if (!draftTitle.trim()) { setFormError('Укажите название задачи.'); return }
    if (draftTitle.trim().length > 255 || draftDescription.length > 50000) { setFormError('Название должно быть не длиннее 255 символов, описание — 50 000.'); return }
    if (draftStart && draftDue && draftDue < draftStart) { setFormError('Дедлайн не может быть раньше планового начала.'); return }
    setFormError(''); update.mutate()
  }
  function chooseStatus(value: string) {
    const next = value as TaskStatus
    if (!ALLOWED_TRANSITIONS[currentTask.status].includes(next)) return
    if (next === 'not_relevant' || currentTask.status === 'successful') { setPendingStatus(next); return }
    transition.mutate({ status: next, transitionReason: '' })
  }

  return <div className={"modal-backdrop"+(closing?" closing":"")} onMouseDown={event => { if (event.target === event.currentTarget) requestClose() }}>
    <section className={"task-dialog"+(closing?" closing":"")} role="dialog" aria-modal="true" aria-label="Карточка задачи">
      <header className="dialog-header">
        <div className="dialog-title"><div className="eyebrow">ЗАДАЧА / {currentTask.id.slice(0, 8).toUpperCase()}</div>{editing?<input className="dialog-title-edit" aria-label="Название задачи" autoFocus maxLength={255} value={draftTitle} onChange={event=>setDraftTitle(event.target.value)}/>:<h2>{currentTask.title}</h2>}</div>
        <div className="dialog-header-actions">{canEdit && !editing && <button type="button" className="button secondary" onClick={beginEditing}>Изменить</button>}{canEdit && editing && <button type="button" className="button primary" disabled={!draftTitle.trim()||update.isPending} onClick={saveChanges}><Save size={14}/>{update.isPending?'Сохраняем…':'Сохранить'}</button>}{canEdit && !editing && !currentTask.archived_at && (archiveConfirm ? <><button type="button" className="button secondary" onClick={()=>setArchiveConfirm(false)}>Отмена</button><button type="button" className="button danger-ghost" disabled={!archiveReady||archive.isPending} onClick={()=>archive.mutate()}>{archiveReady?'Подтвердить':'Подтвердите через 3 с'}</button></> : <button type="button" className="button danger-ghost" disabled={archive.isPending} onClick={()=>setArchiveConfirm(true)}>Архивировать</button>)}{currentTask.archived_at && canEdit && <button type="button" className="button secondary" disabled={unarchive.isPending} onClick={()=>unarchive.mutate()}>Восстановить</button>}<button type="button" className="icon-btn" onClick={requestClose} aria-label="Закрыть"><X /></button></div>
      </header>
      <div className="dialog-layout">
        <div className="dialog-main">
          <div className="task-properties">
            <label>Статус<AppSelect disabled={!canTransition || nextStatuses.length === 0} value={currentTask.status} onChange={event => chooseStatus(event.target.value)}><option value={currentTask.status}>{STATUS_LABELS[currentTask.status]}</option>{nextStatuses.map(status => <option key={status} value={status}>{STATUS_LABELS[status]}</option>)}</AppSelect></label>
            <label>Приоритет{editing?<AppSelect value={draftPriority} onChange={event=>setDraftPriority(event.target.value as Priority)}>{Object.entries(PRIORITY_LABELS).map(([value,label])=><option key={value} value={value} style={{color:PRIORITY_OPTION_COLORS[value as Priority],fontWeight:650}}>{label}</option>)}</AppSelect>:canEdit?<AppSelect value={currentTask.priority} onChange={event=>priorityUpdate.mutate(event.target.value as Priority)}>{Object.entries(PRIORITY_LABELS).map(([value,label])=><option key={value} value={value} style={{color:PRIORITY_OPTION_COLORS[value as Priority],fontWeight:650}}>{label}</option>)}</AppSelect>:<span className={'priority '+priorityClass[currentTask.priority]}><i/>{PRIORITY_LABELS[currentTask.priority]}</span>}{priorityUpdate.error&&<small className="form-error">Не удалось изменить приоритет.</small>}</label>
            <label>Плановое начало{editing?<DatePicker value={draftStart} max={draftDue||undefined} onChange={setDraftStart}/>:<span>{displayDate(currentTask.planned_start_date)}</span>}</label>
            <label>Фактическое начало<span>{currentTask.working_started_date?displayDate(currentTask.working_started_date):'Не начаты'}</span></label>
            <label>Срок выполнения{editing?<DatePicker value={draftDue} min={draftStart||undefined} onChange={setDraftDue}/>:<span className={isOverdue(currentTask)?'due overdue':'due'}>{displayDate(currentTask.planned_due_date)}</span>}</label>
          </div>
          {user.role==='admin'&&<section className="task-helpdesk-links"><div className="section-heading"><h3>Заявки Helpdesk</h3><span>{helpdeskLinks.data?.items.length??0}</span></div>{helpdeskLinks.isLoading?<small className="muted">Проверяем связанные заявки…</small>:helpdeskLinks.data?.items.length?helpdeskLinks.data.items.map(q=><button type="button" className="task-helpdesk-link" key={q.id} onClick={()=>window.dispatchEvent(new CustomEvent('defitracker:open-request',{detail:{id:q.id}}))}><span className="task-helpdesk-link-icon"><Link2 size={14}/></span><span><b>{q.title}</b><small>{q.status} · {new Date(q.submitted_at).toLocaleDateString('ru-RU')}</small></span><ChevronRight size={14}/></button>):<small className="muted">К этой задаче пока не привязаны заявки.</small>}</section>}<section className="dialog-section task-attachments"><div className="section-heading"><h3>Вложения</h3><span>{taskAttachments.data?.items.length??0}</span></div>{taskAttachments.isLoading?<small className="muted">Загружаем файлы…</small>:taskAttachments.error?<small className="form-error">Не удалось загрузить список файлов.</small>:null}{attachmentError&&<small className="form-error">{attachmentError}</small>}<FileAttachmentList items={taskAttachments.data?.items??[]} onOpen={item=>void openTaskAttachment(item)} onRemove={item=>void removeTaskAttachment(item)} onAdd={files=>void addTaskAttachments(files)}/></section><div className="task-extra-meta">
            <div><small>Создатель</small><b>{usersById.has(currentTask.created_by)?`${usersById.get(currentTask.created_by)?.first_name??''} ${usersById.get(currentTask.created_by)?.last_name??''}`.trim():'Загрузка…'}</b></div>
            <div><small>Создана</small><b>{new Date(currentTask.created_at).toLocaleString('ru-RU')}</b></div>
            <div><small>Тип</small><b>{currentTask.type==='regular'?'Повторяющаяся':'Обычная'}</b></div>
          </div>
          {pendingStatus&&<section className="reason-panel"><label>Причина перехода<input required maxLength={2000} value={reason} onChange={event=>setReason(event.target.value)} placeholder="Укажите причину"/></label><div className="dialog-footer"><button type="button" className="button secondary" onClick={()=>{setPendingStatus(null);setReason('')}}>Отмена</button><button type="button" className="button primary" disabled={!reason.trim()||transition.isPending} onClick={()=>transition.mutate({status:pendingStatus,transitionReason:reason.trim()})}>Подтвердить</button></div></section>}
          <section className="dialog-section"><h3>Описание</h3>{editing?<><NotesRichEditor value={draftDescription} onChange={value=>setDraftDescription(value.length<=50000?value:value.slice(0,50000))} onOpen={(kind,id)=>window.dispatchEvent(new CustomEvent('defitracker:open-'+kind,{detail:{id}}))}/><div className="task-note-tools"><label>Вставить ссылку на заметку<AppSelect value={noteToInsert} onChange={event=>{const id=event.target.value;setNoteToInsert('');const note=notes.data?.items.find(item=>item.id===id);if(note){const token='[[note:'+note.id+'|'+note.title.replaceAll('\\',' ').replaceAll(']',' ').replaceAll('|',' ').trim()+']]';setDraftDescription(value=>(value&&!value.endsWith('\n')?'\n':'')+token)}}}><option value="">Выберите заметку…</option>{(notes.data?.items??[]).map((note:Note)=><option key={note.id} value={note.id}>{note.title}</option>)}</AppSelect></label><button type="button" className="button secondary" onClick={()=>window.dispatchEvent(new Event('defitracker:new-note'))}>Создать заметку</button></div><small className="field-hint">{draftDescription.length.toLocaleString('ru-RU')} / 50 000 · ссылка открывает заметку в отдельном окне</small></>:<p className="description-text"><TaskDescription value={currentTask.description||'Описание не добавлено.'}/></p>}</section>
          <section className="dialog-section"><div className="section-heading"><h3>Исполнители</h3><span>{editing?draftAssignees.length:currentTask.assignee_ids.length}</span></div>
            {editing?<AssigneePicker selected={draftAssignees} users={directory.data?.items??[]} onChange={setDraftAssignees}/>:<div className="task-assignee-list">{currentTask.assignee_ids.length?currentTask.assignee_ids.map(id=>{const assignee=usersById.get(id);return <span className="assignee-chip" key={id}><UserAvatar user={assignee} small/>{assignee?assignee.first_name+' '+assignee.last_name:id.slice(0,8)}</span>}):<span className="muted">Исполнители не назначены.</span>}</div>}{currentTask.type==='regular'&&<small className="task-cycle-note">Период серии · № {currentTask.cycle_number}</small>}
          </section>
          {editing&&user.role==='admin'&&<section className="dialog-section task-based-on-field">
            <div className="section-heading"><h3>На основании</h3><span>{(helpdeskLinks.data?.items.length??0)+draftHelpdeskRequestIDs.length}</span></div>
            {(helpdeskLinks.data?.items??[]).length>0&&<div className="task-based-on-selected-list"><small className="muted">Уже привязаны к задаче:</small>{helpdeskLinks.data?.items.map(q=><span className="task-based-on-selected" key={q.id}><b>{q.title}</b><small>{q.status}</small><button type="button" className="icon-btn" title="Отвязать заявку от задачи" aria-label={'Отвязать заявку '+q.title} disabled={unlinkHelpdeskRequest.isPending} onClick={()=>unlinkHelpdeskRequest.mutate(q.id)}>×</button></span>)}</div>}
            <small className="muted">Можно добавить несколько новых, отложенных, рассматриваемых или уже принятых заявок. Существующие связи сохраняются.</small>
            <input type="search" value={draftRequestSearch} onChange={e=>setDraftRequestSearch(e.target.value)} placeholder="Найти заявку по теме, сотруднику или отделу…"/>
            <div className="task-based-on-results task-based-on-multiple">{helpdeskRequests.isLoading?<small className="muted">Загружаем заявки…</small>:eligibleHelpdeskRequests.length?eligibleHelpdeskRequests.map(q=><label key={q.id}><input type="checkbox" checked={draftHelpdeskRequestIDs.includes(q.id)} onChange={e=>setDraftHelpdeskRequestIDs(old=>e.target.checked?[...old,q.id]:old.filter(id=>id!==q.id))}/><span className={'helpdesk-status status-'+q.status}>{q.status==='new'?'Новая':q.status==='deferred'?'Отложена':q.status==='accepted'?'Принята':'На рассмотрении'}</span><b>{q.title}</b><small>{q.first_name} {q.last_name} · {q.department}</small></label>):<small className="muted">Подходящих заявок не найдено.</small>}</div>
            {helpdeskRequests.error&&<p className="form-error">Не удалось загрузить список заявок.</p>}
            {unlinkHelpdeskRequest.error&&<p className="form-error">Не удалось отвязать заявку. Обновите карточку задачи и повторите действие.</p>}
          </section>}
          {editing&&<>{(formError||update.error)&&<p className="form-error">{formError||update.error?.message}</p>}<div className="dialog-footer task-edit-actions"><button type="button" className="button secondary" onClick={()=>setEditing(false)}>Отмена</button></div></>}


        </div>
        <aside className="dialog-comments">
          <section className="dialog-section comments-section">
            <div className="section-heading"><h3>Комментарии</h3><span>{comments.data?.items.length ?? 0}</span></div>
            <div className="comment-composer"><NotesRichEditor value={comment} onChange={value=>setComment(value.slice(0,10000))}/><button type="button" className="button primary" disabled={!comment.trim() || addComment.isPending} onClick={() => addComment.mutate()}>Отправить</button></div>
            {addComment.error && <p className="form-error">{addComment.error.message}</p>}
            {editComment.error && <p className="form-error">{editComment.error.message}</p>}
            {comments.isLoading ? <p className="muted">Загружаем комментарии…</p> : comments.error ? <p className="form-error">Не удалось загрузить комментарии.</p> : comments.data?.items.slice().reverse().map(item => {
              const author = usersById.get(item.author_id)
              const canEditComment = item.author_id === user.id || user.role === 'admin'
              const isEditingComment = editingCommentId === item.id
              return <article className="comment" key={item.id}><UserAvatar user={author} small/><div className="comment-content">
                <div className="comment-meta"><b>{item.author_id === user.id ? 'Вы' : author ? author.first_name + ' ' + author.last_name : 'Участник команды'}</b><time>{new Date(item.created_at).toLocaleString('ru-RU')}{item.updated_at !== item.created_at ? ' · изменён' : ''}</time></div>
                {isEditingComment ? <div className="comment-edit"><NotesRichEditor value={editingCommentText} onChange={value=>setEditingCommentText(value.slice(0,10000))}/><div className="comment-edit-actions"><button type="button" className="button secondary" onClick={() => { setEditingCommentId(null); setEditingCommentText('') }}>Отмена</button><button type="button" className="button primary" disabled={!editingCommentText.trim() || editComment.isPending} onClick={() => editComment.mutate()}>Сохранить</button></div></div> : <TaskDescription value={item.content}/>}
                {canEditComment && !isEditingComment && <button type="button" className="comment-edit-trigger" onClick={() => { setEditingCommentId(item.id); setEditingCommentText(item.content); editComment.reset() }}><Pencil size={12}/>Изменить</button>}
              </div></article>
            })}
          </section>
        </aside>
        <aside className="dialog-history"><div className="section-heading"><h3>История изменений</h3></div>
          {history.isLoading ? <p className="muted">Загружаем историю…</p> : history.error ? <p className="form-error">Не удалось загрузить историю.</p> : history.data?.items.length ? history.data.items.map(item => (
            <div className="history-item" key={item.id} title={`${historyDetails(item)}${item.reason ? ' · Причина: '+item.reason : ''}`}><i /><div><b>{item.type==='status_changed'?'Статус изменён':item.type==='updated'?'Данные изменены':historyEventLabel(item.type)}</b><time>{new Date(item.created_at).toLocaleString('ru-RU')}</time><span className="history-actor">{item.actor_name||'Система'}</span><div className="history-details">{historyDetails(item)}</div>{item.reason&&<div className="history-details">Причина: {item.reason}</div>}</div></div>
          )) : <p className="muted">Изменений пока нет.</p>}
        </aside>
      </div>
    </section>
  </div>
}

export function CreateTask({ onClose, onCreated, initialStatus='planned', initialHelpdeskRequestIds=[], initialAssigneeId='', initialStartDate='' }: { onClose: () => void; onCreated: () => void; initialStatus?:TaskStatus; initialHelpdeskRequestIds?:string[]; initialAssigneeId?:string; initialStartDate?:string }) {
  const queryClient = useQueryClient()
  // Escape закрывает окно даже тогда, когда курсор находится в поле ввода.
  useEffect(() => {
    const closeOnEscape = (event: KeyboardEvent) => { if (event.key === 'Escape') { event.preventDefault(); requestClose() } }
    window.addEventListener('keydown', closeOnEscape)
    return () => window.removeEventListener('keydown', closeOnEscape)
  }, [onClose])
  const [closing,setClosing]=useState(false)
  const requestClose=()=>{if(closing)return;setClosing(true);window.setTimeout(onClose,modalExitDelay())}
  const currentUser = getStoredUser()
  const [title, setTitle] = useState('')
  const [initialReason,setInitialReason]=useState('')
  const [description, setDescription] = useState('')
  const [priority, setPriority] = useState<Priority>('normal')
  const [start, setStart] = useState(initialStartDate)
  const [due, setDue] = useState('')
  const [assignees, setAssignees] = useState<string[]>(initialAssigneeId?[initialAssigneeId]:currentUser?.id?[currentUser.id]:[])
  const [basedOnRequests, setBasedOnRequests] = useState<string[]>(initialHelpdeskRequestIds)
  const [requestSearch, setRequestSearch] = useState('')
  const [formError, setFormError] = useState('')
  const directory = useQuery({ queryKey: ['directory'], queryFn: api.directory })
  const helpdeskRequests = useQuery({queryKey:['helpdesk','requests'],queryFn:api.helpdeskRequests,enabled:currentUser?.role==='admin'})
  const eligibleRequests = (helpdeskRequests.data?.items??[]).filter(q=>['new','under_review','deferred','accepted'].includes(q.status) && (q.title+' '+q.last_name+' '+q.first_name+' '+q.department).toLocaleLowerCase('ru-RU').includes(requestSearch.toLocaleLowerCase('ru-RU')))
  const mutation = useMutation({
    mutationFn: async () => {
      const reason=initialStatus==='not_relevant'?initialReason.trim():''
      if(initialStatus==='not_relevant'&&!reason.trim())throw new Error('Создание отменено: для статуса «Неактуально» требуется причина.')
      const created = await api.createTask({ title: title.trim(), description, priority, planned_start_date: start, planned_due_date: due, assignee_ids: assignees, helpdesk_request_ids:basedOnRequests })
      const paths:Record<TaskStatus,TaskStatus[]>={planned:[],in_progress:['in_progress'],reassessment:['in_progress','reassessment'],testing:['in_progress','testing'],successful:['in_progress','testing','successful'],not_relevant:['not_relevant']}
      for(const status of paths[initialStatus]) await api.transition(created.id,status,reason)
      return created
    },
    onSuccess: () => { queryClient.invalidateQueries({queryKey:['helpdesk','requests']}); setClosing(true); window.setTimeout(onCreated,modalExitDelay()) },
  })
  function submit() {
    if (!title.trim()) { setFormError('Укажите название задачи.'); return }
    if (title.trim().length > 255 || description.length > 50000) { setFormError('Название должно быть не длиннее 255 символов, описание — 50 000.'); return }
    if (start && due && due < start) { setFormError('Дедлайн не может быть раньше планового начала.'); return }
    setFormError(''); mutation.mutate()
  }
  return <div className={"modal-backdrop"+(closing?" closing":"")} onMouseDown={event => { if (event.target === event.currentTarget) requestClose() }}>
    <form className={"create-dialog task-form-dialog"+(closing?" closing":"")} role="dialog" aria-modal="true" onSubmit={event => { event.preventDefault(); submit() }}>
      <header className="dialog-header"><div><div className="eyebrow">НОВАЯ ЗАДАЧА</div><h2>Создать задачу</h2></div><button type="button" className="icon-btn" onClick={requestClose} aria-label="Закрыть"><X /></button></header>
      <div className="create-dialog-body">
        <p className="task-skeleton-hint">Можно начать с одной строки — название обязательно, остальные сведения добавите позже. {initialStatus!=='planned'&&<>Новая задача будет добавлена в колонку «{STATUS_LABELS[initialStatus]}».</>}</p>
        <label>Название<input autoFocus required maxLength={255} placeholder="Например, подготовить отчёт" value={title} onChange={event => setTitle(event.target.value)} /></label>
        <div className="task-create-description"><b>Описание</b><NotesRichEditor value={description} onChange={value=>setDescription(value.slice(0,50000))}/><small className="field-hint">{description.length.toLocaleString('ru-RU')} / 50 000</small></div>
        <div className="form-row">
          <label>Приоритет<AppSelect value={priority} onChange={event => setPriority(event.target.value as Priority)}>{Object.entries(PRIORITY_LABELS).map(([value, label]) => <option key={value} value={value} style={{color:PRIORITY_OPTION_COLORS[value as Priority],fontWeight:650}}>{label}</option>)}</AppSelect></label>
          <label><span><CalendarDays size={13} />Плановое начало</span><DatePicker value={start} max={due || undefined} onChange={setStart} /></label>
          <label><span><CalendarDays size={13} />Дедлайн</span><DatePicker value={due} min={start || undefined} onChange={setDue} /></label>
        </div>
        <div className="assignee-field"><div className="field-label">Исполнители <small>Можно выбрать нескольких</small></div>
          {directory.isLoading ? <p className="muted">Загружаем список сотрудников…</p> : <AssigneePicker selected={assignees} users={directory.data?.items ?? []} onChange={setAssignees} />}
          {directory.error && <p className="form-error">Не удалось загрузить список сотрудников.</p>}
        </div>
        {currentUser?.role==='admin'&&<div className="task-based-on-field">
          <div className="field-label">На основании <small>Необязательно · можно выбрать несколько заявок: новые, на рассмотрении и отложенные</small></div>
          <input type="search" value={requestSearch} onChange={e=>setRequestSearch(e.target.value)} placeholder="Найти заявку по теме, сотруднику или отделу…"/>
          {basedOnRequests.length>0&&<div className="task-based-on-selected-list">{basedOnRequests.map(id=>{const q=eligibleRequests.find(item=>item.id===id)??helpdeskRequests.data?.items.find(item=>item.id===id);return <span className="task-based-on-selected" key={id}><b>{q?.title??'Заявка выбрана'}</b><button type="button" className="icon-btn" title="Убрать заявку" onClick={()=>setBasedOnRequests(old=>old.filter(item=>item!==id))}>×</button></span>})}</div>}
          <div className="task-based-on-results task-based-on-multiple">{helpdeskRequests.isLoading?<small className="muted">Загружаем заявки…</small>:eligibleRequests.length?eligibleRequests.map(q=><label key={q.id}><input type="checkbox" checked={basedOnRequests.includes(q.id)} onChange={e=>setBasedOnRequests(old=>e.target.checked?[...old,q.id]:old.filter(id=>id!==q.id))}/><span className={'helpdesk-status status-'+q.status}>{q.status==='new'?'Новая':q.status==='deferred'?'Отложена':q.status==='accepted'?'Принята':'На рассмотрении'}</span><b>{q.title}</b><small>{q.first_name} {q.last_name} · {q.department}</small></label>):<small className="muted">Подходящих заявок не найдено.</small>}</div>
          {helpdeskRequests.error&&<p className="form-error">Не удалось загрузить список заявок.</p>}
        </div>}
        {initialStatus==='not_relevant'&&<label>Причина неактуальности<textarea value={initialReason} onChange={e=>setInitialReason(e.target.value)} required maxLength={2000}/></label>}
        {(formError || mutation.error) && <p className="form-error">{formError || mutation.error?.message}</p>}
      </div>
      <div className="dialog-footer create-dialog-actions"><button type="button" className="button secondary" onClick={requestClose}>Отмена</button><button type="submit" className="button primary" disabled={!title.trim() || (initialStatus==='not_relevant'&&!initialReason.trim()) || mutation.isPending}>Создать задачу</button></div>
    </form>
  </div>
}
