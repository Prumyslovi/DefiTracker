import { useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { Activity, AlertTriangle, CheckCircle2, Clock3, ListTodo, TrendingUp } from 'lucide-react'
import { api, fetchAllTasks, getStoredUser } from '../../api'
import { PRIORITY_LABELS, STATUSES, STATUS_LABELS, type Dashboard, type Priority, type Task, type TaskStatus } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'
import { dateDaysAgo, toLocalDate } from '../../shared/lib/date'

const STATUS_COLORS: Record<TaskStatus, string> = {
  planned: '#8290A3', in_progress: '#4C9BE8', reassessment: '#E4A84F',
  testing: '#A78BFA', successful: '#35B58A', not_relevant: '#697386',
}
const MEETING_RESPONSE_LABELS={pending:'Ожидает ответа',attending:'Подтверждено',not_attending:'Отказ',time_proposed:'Предложен перенос'}
const MEETING_RESPONSE_COLORS={pending:'#8290A3',attending:'#35B58A',not_attending:'#E46D78',time_proposed:'#E4A84F'}
const MEETING_STATUS_LABELS={scheduled:'Запланировано',cancelled:'Отменено'}
const HELPDESK_STATUS_LABELS:Record<string,string>={new:'Не уточнена',under_review:'На рассмотрении',accepted:'Принята',rejected:'Отказ',deferred:'Отложена',completed:'Завершена'}
const MEETING_STATUS_COLORS={scheduled:'#4C9BE8',cancelled:'#8290A3'}
const PRIORITY_COLORS: Record<Priority, string> = {
  undefined:'#8290A3', low: '#8290A3', normal: '#4C9BE8', high: '#E4A84F', critical: '#E46D78',
}

function Distribution({ title, values, labels, colors }: {
  title: string
  values: Record<string, number>
  labels: Record<string, string>
  colors: Record<string, string>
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
    <div className="panel-heading"><h2>{title}</h2><span>{total} задач</span></div>
    {total === 0 ? <div className="chart-empty">Нет данных для распределения</div> : <div className="distribution-content">
      <div key={entries.map(([key,value])=>key+value).join("-")} className="donut-chart" style={{ background: `conic-gradient(${gradient})` }} role="img" aria-label={`${title}: ${total} задач`}>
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
  return <section key={data.map(point=>point.date+point.created+point.completed).join("|")} className="panel analytics-trend">
    <div className="panel-heading"><div><h2>Динамика работы</h2><p className="muted">Количество созданных и завершённых циклов по дням</p></div>
      <div className="chart-legend"><span><i className="legend-created"/>Создано</span><span><i className="legend-completed"/>Завершено</span></div>
    </div>
    {data.length === 0 ? <div className="chart-empty">Нет событий за выбранный период</div> : <div className="line-chart-scroll">
      <svg className="line-chart" viewBox={`0 0 ${width} ${height}`} role="img" aria-label="График создания и завершения задач">
        {ticks.map((tick, index) => <g key={index}><line x1={left} x2={width-right} y1={y(tick)} y2={y(tick)} className="chart-grid-line"/><text x={left-10} y={y(tick)+4} textAnchor="end" className="chart-axis-label">{tick}</text></g>)}
        <polyline points={line('created')} className="chart-line-created"/>
        <polyline points={line('completed')} className="chart-line-completed"/>
        {data.map((point, index) => <g key={point.date}>
          <circle cx={x(index)} cy={y(point.created)} r="3" className="chart-point-created"><title>{point.date}: создано {point.created}</title></circle>
          <circle cx={x(index)} cy={y(point.completed)} r="3" className="chart-point-completed"><title>{point.date}: завершено {point.completed}</title></circle>
        </g>)}
        {labels.map(point => { const index = data.indexOf(point); return <text key={point.date} x={x(index)} y={height-10} textAnchor="middle" className="chart-axis-label">{point.date.slice(5).replace('-', '.')}</text> })}
      </svg>
    </div>}
  </section>
}

function MetricCard({ label, value, detail, icon: Icon, tone }: {
  label: string; value: number; detail: string; icon: typeof Activity; tone: string
}) {
  return <article className={`analytics-kpi ${tone}`}>
    <div className="analytics-kpi-top"><span>{label}</span><i><Icon size={18}/></i></div>
    <strong>{value.toLocaleString('ru-RU')}</strong><small>{detail}</small>
  </article>
}

export function AnalyticsPage() {
  const [periodMode,setPeriodMode]=useState<'day'|'week'|'two_weeks'|'month'|'custom'|'all'>('month')
  const [customFrom,setCustomFrom]=useState(()=>dateDaysAgo(toLocalDate(new Date()),29))
  const [customTo,setCustomTo]=useState(()=>toLocalDate(new Date()))
  const [employee, setEmployee] = useState(()=>{const user=getStoredUser();return user?.role==='admin'?'':user?.id??''})
  const navigate=useNavigate()
  const currentUser=getStoredUser()
  const directory = useQuery({ queryKey: ['directory'], queryFn: api.directory })
  const dashboardTasksQuery=useQuery({queryKey:['dashboard-tasks'],queryFn:()=>fetchAllTasks(new URLSearchParams({type:'standard'}))})
  const meetingsQuery=useQuery({queryKey:['dashboard-meetings'],queryFn:api.meetings})
  const helpdeskQuery=useQuery({queryKey:['dashboard-helpdesk'],queryFn:api.helpdeskRequests,enabled:currentUser?.role==='admin'})
  const period = useMemo(() => {
    const end=toLocalDate(new Date())
    if(periodMode==='all')return {from:'1970-01-01',to:end}
    if(periodMode==='custom')return {from:customFrom||end,to:customTo>=customFrom?customTo:customFrom}
    const days=periodMode==='day'?0:periodMode==='week'?6:periodMode==='two_weeks'?13:29
    return {from:dateDaysAgo(end,days),to:end}
  },[periodMode,customFrom,customTo])
  const periodDays=Math.max(1,Math.floor((new Date(period.to+'T00:00:00').getTime()-new Date(period.from+'T00:00:00').getTime())/86400000)+1)
  const query = useQuery({
    queryKey: ['dashboard', period.from, period.to, employee],
    queryFn: () => api.dashboard(period.from, period.to, employee),
  })
  const data = query.data
  const selectedEmployee = directory.data?.items.find(user => user.id === employee)
  const allTasks=dashboardTasksQuery.data??[]
  const teamTasks=allTasks.filter(task=>!employee||task.assignee_ids.includes(employee))
  const isOpenTask=(task:Task)=>!['successful','not_relevant'].includes(task.status)
  const dueOrder=(a:Task,b:Task)=>(a.planned_due_date??'9999-12-31').localeCompare(b.planned_due_date??'9999-12-31')
  const hotTasks=teamTasks.filter(task=>['critical','high'].includes(task.priority)&&isOpenTask(task)).sort((a,b)=>{const priority:Record<string,number>={critical:0,high:1,normal:2,low:3};const order=(priority[a.priority??'normal']??9)-(priority[b.priority??'normal']??9);return order||dueOrder(a,b)}).slice(0,5)
  const myTasks=allTasks.filter(task=>Boolean(currentUser?.id)&&task.assignee_ids.includes(currentUser!.id)&&isOpenTask(task)).sort(dueOrder).slice(0,5)
  const planningTasks=teamTasks.filter(task=>task.status==='planned').sort(dueOrder).slice(0,5)
  const unassignedTasks=teamTasks.filter(task=>task.assignee_ids.length===0&&isOpenTask(task)).sort(dueOrder).slice(0,5)
  const today=toLocalDate(new Date())
  const deadlineLimit=new Date();deadlineLimit.setDate(deadlineLimit.getDate()+14)
  const deadlineEnd=toLocalDate(deadlineLimit)
  const upcomingDeadlines=teamTasks.filter(task=>Boolean(task.planned_due_date)&&isOpenTask(task)&&String(task.planned_due_date).slice(0,10)>=today&&String(task.planned_due_date).slice(0,10)<=deadlineEnd).sort(dueOrder).slice(0,5)
  const upcomingMeetings=(meetingsQuery.data?.items??[]).filter(meeting=>meeting.status==='scheduled'&&new Date(meeting.starts_at).getTime()>=Date.now()&&(!employee||meeting.internal_participants.some(person=>person.user_id===employee))).sort((a,b)=>a.starts_at.localeCompare(b.starts_at)).slice(0,5)
  const rescheduledMeetings=(meetingsQuery.data?.items??[]).filter(meeting=>meeting.status==='scheduled'&&(!employee||meeting.internal_participants.some(person=>person.user_id===employee))&&(meeting.internal_participants.some(person=>person.response==='time_proposed')||meeting.submitter_participants.some(person=>person.response==='time_proposed'))).sort((a,b)=>a.starts_at.localeCompare(b.starts_at)).slice(0,5)
  const helpdeskItems=(helpdeskQuery.data?.items??[]).filter(request=>['new','under_review','deferred'].includes(request.status))
  const taskTotal = (user: Dashboard['employee_load'][number]) => Object.values(user.tasks_by_status ?? {}).reduce((sum, count) => sum + (count ?? 0), 0)
  return <div className="page-stack analytics-page">
    <PageHeading title="Дашборд" subtitle="Рабочие показатели команды и распределение нагрузки"/>
    <div className="analytics-toolbar">
      <label><span>Состав команды</span><select value={employee} onChange={event => setEmployee(event.target.value)}>
        <option value="">Вся команда</option>{directory.data?.items.map(user => <option key={user.id} value={user.id}>{user.first_name} {user.last_name}</option>)}
      </select></label>
      <label><span>Отчётный период</span><select value={periodMode} onChange={event=>setPeriodMode(event.target.value as typeof periodMode)}>
        <option value="day">День</option><option value="week">Неделя</option><option value="two_weeks">Две недели</option><option value="month">Месяц</option><option value="custom">Произвольный период</option><option value="all">За всё время</option>
      </select></label>
      {periodMode==='custom'&&<><label><span>С даты</span><input type="date" value={customFrom} max={customTo} onChange={event=>setCustomFrom(event.target.value)}/></label><label><span>По дату</span><input type="date" value={customTo} min={customFrom} onChange={event=>setCustomTo(event.target.value)}/></label></>}
      <div className="analytics-period"><small>Период с учётом московского календаря</small><b>{period.from} — {period.to}</b></div>
    </div>
    {query.isLoading ? <div className="empty-state">Загружаем аналитику…</div> : query.error ? <div className="empty-state error-state">Не удалось загрузить аналитику. Проверьте соединение и повторите попытку.</div> : data && <>
      <div className="dashboard-work-widgets">
        <section className="panel dashboard-work-widget"><header><div><h2>Мои задачи</h2><p className="muted">Открытые задачи, назначенные вам</p></div><b>{myTasks.length}</b></header>{dashboardTasksQuery.isLoading?<p className="muted">Загружаем задачи…</p>:dashboardTasksQuery.isError?<p className="form-error">Не удалось загрузить задачи.</p>:myTasks.length===0?<p className="muted">У вас нет открытых задач.</p>:myTasks.map(task=><button type="button" className="dashboard-work-row" key={task.id} onClick={()=>window.dispatchEvent(new CustomEvent('defitracker:open-task',{detail:{id:task.id}}))}><span><b>{task.title}</b><small>{STATUS_LABELS[task.status]} · {task.planned_due_date?'срок '+String(task.planned_due_date).slice(0,10):'без срока'}</small></span></button>)}</section>
        <section className="panel dashboard-work-widget"><header><div><h2>Планирование</h2><p className="muted">Задачи, которые ещё не перешли в работу</p></div><b>{planningTasks.length}</b></header>{dashboardTasksQuery.isLoading?<p className="muted">Загружаем задачи…</p>:dashboardTasksQuery.isError?<p className="form-error">Не удалось загрузить задачи.</p>:planningTasks.length===0?<p className="muted">Запланированных задач нет.</p>:planningTasks.map(task=><button type="button" className="dashboard-work-row" key={task.id} onClick={()=>window.dispatchEvent(new CustomEvent('defitracker:open-task',{detail:{id:task.id}}))}><span><b>{task.title}</b><small>{task.planned_start_date?'Начало '+String(task.planned_start_date).slice(0,10):'Начало не задано'} · {task.planned_due_date?'срок '+String(task.planned_due_date).slice(0,10):'без срока'}</small></span></button>)}</section>
        <section className="panel dashboard-work-widget"><header><div><h2>Ближайшие сроки</h2><p className="muted">Открытые задачи со сроком в ближайшие 14 дней</p></div><b>{upcomingDeadlines.length}</b></header>{dashboardTasksQuery.isLoading?<p className="muted">Загружаем задачи…</p>:dashboardTasksQuery.isError?<p className="form-error">Не удалось загрузить задачи.</p>:upcomingDeadlines.length===0?<p className="muted">Ближайших сроков нет.</p>:upcomingDeadlines.map(task=><button type="button" className="dashboard-work-row" key={task.id} onClick={()=>window.dispatchEvent(new CustomEvent('defitracker:open-task',{detail:{id:task.id}}))}><span><b>{task.title}</b><small>{STATUS_LABELS[task.status]} · срок {String(task.planned_due_date).slice(0,10)}</small></span></button>)}</section>
        <section className="panel dashboard-work-widget"><header><div><h2>Задачи без исполнителя</h2><p className="muted">Открытые задачи, требующие назначения</p></div><b>{unassignedTasks.length}</b></header>{dashboardTasksQuery.isLoading?<p className="muted">Загружаем задачи…</p>:dashboardTasksQuery.isError?<p className="form-error">Не удалось загрузить задачи.</p>:unassignedTasks.length===0?<p className="muted">Все открытые задачи назначены.</p>:unassignedTasks.map(task=><button type="button" className="dashboard-work-row" key={task.id} onClick={()=>window.dispatchEvent(new CustomEvent('defitracker:open-task',{detail:{id:task.id}}))}><span><b>{task.title}</b><small>{STATUS_LABELS[task.status]} · {PRIORITY_LABELS[task.priority]}</small></span></button>)}</section>
        <section className="panel dashboard-work-widget"><header><div><h2>Предложения переноса</h2><p className="muted">Участники предложили другое время встречи</p></div><b>{rescheduledMeetings.length}</b></header>{meetingsQuery.isLoading?<p className="muted">Загружаем встречи…</p>:rescheduledMeetings.length===0?<p className="muted">Предложений переноса нет.</p>:rescheduledMeetings.map(meeting=><button type="button" className="dashboard-work-row" key={meeting.id} onClick={()=>navigate('/meetings?meeting='+encodeURIComponent(meeting.id))}><span><b>{meeting.title}</b><small>{meeting.internal_participants.filter(person=>person.response==='time_proposed').length+meeting.submitter_participants.filter(person=>person.response==='time_proposed').length} предложений · {new Date(meeting.starts_at).toLocaleString('ru-RU',{dateStyle:'short',timeStyle:'short'})}</small></span></button>)}</section>
        <section className="panel dashboard-work-widget"><header><div><h2>Горячие задачи</h2><p className="muted">Открытые задачи с высоким и критическим приоритетом</p></div><b>{hotTasks.length}</b></header>{dashboardTasksQuery.isLoading?<p className="muted">Загружаем задачи…</p>:dashboardTasksQuery.isError?<p className="form-error">Не удалось загрузить задачи.</p>:hotTasks.length===0?<p className="muted">Нет открытых задач высокого или критического приоритета.</p>:hotTasks.map(task=><button type="button" className="dashboard-work-row" key={task.id} onClick={()=>window.dispatchEvent(new CustomEvent('defitracker:open-task',{detail:{id:task.id}}))}><span><b>{task.title}</b><small>{STATUS_LABELS[task.status]} · {PRIORITY_LABELS[task.priority]}{task.planned_due_date?' · срок '+task.planned_due_date.slice(0,10):''}</small></span><i className={'priority-dot priority-'+task.priority}/></button>)}</section>
        <section className="panel dashboard-work-widget"><header><div><h2>Ближайшие встречи</h2><p className="muted">Предстоящие встречи команды</p></div><b>{upcomingMeetings.length}</b></header>{meetingsQuery.isLoading?<p className="muted">Загружаем встречи…</p>:upcomingMeetings.length===0?<p className="muted">Предстоящих встреч нет.</p>:upcomingMeetings.map(meeting=><button type="button" className="dashboard-work-row" key={meeting.id} onClick={()=>navigate('/meetings?meeting='+encodeURIComponent(meeting.id))}><span><b>{meeting.title}</b><small>{new Date(meeting.starts_at).toLocaleString('ru-RU',{dateStyle:'short',timeStyle:'short'})}</small></span></button>)}</section>
        {currentUser?.role==='admin'&&<section className="panel dashboard-work-widget"><header><div><h2>Заявки Helpdesk</h2><p className="muted">Входящие обращения, требующие внимания</p></div><b>{helpdeskItems.length}</b></header>{helpdeskQuery.isLoading?<p className="muted">Загружаем заявки…</p>:helpdeskQuery.isError?<p className="form-error">Не удалось загрузить заявки.</p>:helpdeskItems.length===0?<p className="muted">Необработанных заявок нет.</p>:helpdeskItems.slice(0,5).map(request=><button type="button" className="dashboard-work-row" key={request.id} onClick={()=>navigate('/helpdesk?request='+encodeURIComponent(request.id))}><span><b>{request.title}</b><small>{request.last_name} {request.first_name} · {HELPDESK_STATUS_LABELS[request.status]??request.status}</small></span></button>)}</section>}
      </div>
      <div className="analytics-kpi-grid">
        <MetricCard label="Открытые задачи" value={data.open_tasks} detail="Текущее состояние" icon={ListTodo} tone="tone-blue"/>
        <MetricCard label="Завершено" value={data.completed_in_period} detail="За выбранный период" icon={CheckCircle2} tone="tone-green"/>
        <MetricCard label="Просрочено" value={data.overdue_tasks} detail="Среди открытых задач" icon={AlertTriangle} tone="tone-red"/>
        <MetricCard label="Создано" value={data.created_in_period} detail="За выбранный период" icon={TrendingUp} tone="tone-violet"/>
      </div>
      <div className="analytics-insight-grid">
      <section className="panel analytics-flow">
        <div className="panel-heading"><div><h2>Поток задач за период</h2><p className="muted">Сравнение созданных и завершённых задач</p></div><span>{data.created_in_period-data.completed_in_period>0?'Создано больше':data.created_in_period-data.completed_in_period<0?'Завершено больше':'Поровну'}</span></div>
        <div className="analytics-flow-row"><span>Создано</span><div className="analytics-flow-track"><i className="flow-created" style={{width:`${data.created_in_period/Math.max(1,data.created_in_period,data.completed_in_period)*100}%`}}/></div><b>{data.created_in_period}</b></div>
        <div className="analytics-flow-row"><span>Завершено</span><div className="analytics-flow-track"><i className="flow-completed" style={{width:`${data.completed_in_period/Math.max(1,data.created_in_period,data.completed_in_period)*100}%`}}/></div><b>{data.completed_in_period}</b></div>
        <div className="analytics-flow-summary"><div><small>Среднее завершений в день</small><b>{(data.completed_in_period/periodDays).toLocaleString('ru-RU',{maximumFractionDigits:1})}</b></div><div><small>Разница создано/завершено</small><b>{data.created_in_period-data.completed_in_period>0?'+':''}{data.created_in_period-data.completed_in_period}</b></div></div>
      </section>
      <section className="panel analytics-risk">
        <div className="panel-heading"><div><h2>Контроль сроков</h2><p className="muted">Доля просроченных среди открытых задач</p></div><span>{data.open_tasks} открытых</span></div>
        <div className="analytics-risk-value"><strong>{data.open_tasks?Math.round(data.overdue_tasks/data.open_tasks*100):0}%</strong><span>{data.overdue_tasks} из {data.open_tasks} задач</span></div>
        <div className="analytics-risk-track"><i style={{width:`${data.open_tasks?Math.min(100,data.overdue_tasks/data.open_tasks*100):0}%`}}/></div>
        <small className="muted">{data.overdue_tasks===0?'Просроченных задач нет.':data.overdue_tasks===data.open_tasks?'Все открытые задачи просрочены.':'Показатель учитывает только открытые задачи.'}</small>
      </section>
      </div>
      <TrendChart data={data.trend}/>
      <div className="analytics-grid">
        <Distribution title="Задачи по статусам" values={data.by_status} labels={STATUS_LABELS} colors={STATUS_COLORS}/>
        <Distribution title="Задачи по приоритетам" values={data.by_priority} labels={PRIORITY_LABELS} colors={PRIORITY_COLORS}/>
        <Distribution title="Состояние сроков" values={{on_time:Math.max(0,data.open_tasks-data.overdue_tasks),overdue:data.overdue_tasks}} labels={{on_time:"В срок",overdue:"Просрочено"}} colors={{on_time:"#35B58A",overdue:"#E46D78"}}/>
      </div>
      <section className="panel analytics-load">
        <div className="panel-heading"><div><h2>Загруженность по участникам</h2><p className="muted">Распределение задач по текущим статусам; число рядом с фамилией — всего задач</p></div><span>{data.employee_load.length} сотрудников</span></div>
        {data.employee_load.length === 0 ? <div className="chart-empty">Нет сотрудников для отображения</div> : <div className="employee-load-list">{data.employee_load.map(user => {
          const total = taskTotal(user)
          return <div className="employee-load-row" key={user.user_id}>
            <div className="employee-load-heading"><b>{user.last_name} {user.first_name}</b><span>{total} задач · {Object.values(user.meetings_by_status??{}).reduce((sum,value)=>sum+(value??0),0)} встреч</span></div>
            <div className="employee-load-track" role="img" aria-label={user.last_name + ' ' + user.first_name + ': ' + STATUSES.map(status => STATUS_LABELS[status] + ' — ' + (user.tasks_by_status?.[status] ?? 0)).join(', ')}>
              {STATUSES.map(status => { const count = user.tasks_by_status?.[status] ?? 0; return count > 0 ? <i key={status} title={STATUS_LABELS[status] + ': ' + count} style={{ width: (count / Math.max(1,total) * 100) + '%', background: STATUS_COLORS[status] }}/> : null })}
            </div>
            <div className="employee-load-counts">{STATUSES.filter(status => (user.tasks_by_status?.[status] ?? 0) > 0).map(status => <span key={status}><i style={{ background: STATUS_COLORS[status] }}/>{STATUS_LABELS[status]}: <b>{user.tasks_by_status?.[status]}</b></span>)}{user.overdue_tasks > 0 && <span className="employee-load-overdue">Просрочено: <b>{user.overdue_tasks}</b></span>}</div>{Object.values(user.meetings_by_status??{}).some(count=>(count??0)>0)&&<><div className="employee-load-meeting-track">{Object.entries(MEETING_STATUS_LABELS).map(([status,label])=>{const count=user.meetings_by_status?.[status as keyof typeof MEETING_STATUS_LABELS]??0;const total=Object.values(user.meetings_by_status??{}).reduce((sum,value)=>sum+(value??0),0);return count>0?<i key={status} title={label+': '+count} style={{width:(count/Math.max(1,total)*100)+'%',background:MEETING_STATUS_COLORS[status as keyof typeof MEETING_STATUS_COLORS]}}/>:null})}</div><div className="employee-load-counts">{Object.entries(MEETING_STATUS_LABELS).map(([status,label])=>{const count=user.meetings_by_status?.[status as keyof typeof MEETING_STATUS_LABELS]??0;return count>0?<span key={status}><i style={{background:MEETING_STATUS_COLORS[status as keyof typeof MEETING_STATUS_COLORS]}}/>{label}: <b>{count}</b></span>:null})}</div></>}{Object.values(user.meetings_by_response??{}).some(count=>(count??0)>0)&&<><div className="employee-load-meeting-track">{Object.entries(MEETING_RESPONSE_LABELS).map(([response,label])=>{const count=user.meetings_by_response?.[response as keyof typeof MEETING_RESPONSE_LABELS]??0;const totalMeetings=Object.values(user.meetings_by_response??{}).reduce((sum,value)=>sum+(value??0),0);return count>0?<i key={response} title={label+': '+count} style={{width:(count/Math.max(1,totalMeetings)*100)+'%',background:MEETING_RESPONSE_COLORS[response as keyof typeof MEETING_RESPONSE_COLORS]}}/>:null})}</div><div className="employee-load-counts">{Object.entries(MEETING_RESPONSE_LABELS).map(([response,label])=>{const count=user.meetings_by_response?.[response as keyof typeof MEETING_RESPONSE_LABELS]??0;return count>0?<span key={response}><i style={{background:MEETING_RESPONSE_COLORS[response as keyof typeof MEETING_RESPONSE_COLORS]}}/>{label}: <b>{count}</b></span>:null})}</div></>}
          </div>
        })}</div>}
      </section>
      <section className="analytics-footnote"><Clock3 size={16}/><p>Средняя длительность завершённого цикла: <b>{data.average_cycle_hours.toLocaleString('ru-RU', { maximumFractionDigits: 1 })} ч.</b> Нагрузка и просрочки показывают текущее состояние. Созданные и завершённые циклы относятся к выбранному периоду{selectedEmployee ? ` сотрудника ${selectedEmployee.first_name} ${selectedEmployee.last_name}` : ' команды'}.</p></section>
    </>}
  </div>
}
