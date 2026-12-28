import { useState, type FormEvent } from 'react'
import { createPortal } from 'react-dom'
import { useQuery } from '@tanstack/react-query'
import { Activity } from 'lucide-react'
import { api, fetchAllHistoryReport, fetchAllTasks } from '../../api'
import { PRIORITY_LABELS, STATUSES, STATUS_LABELS, type Task, type HistoryReportItem } from '../../types'
import { priorityClass } from '../tasks/taskStyles'
import { PageHeading } from '../../shared/ui/PageHeading'
import { DatePicker } from '../../shared/ui/DatePicker'
import { toLocalDate } from '../../shared/lib/date'
import { DirectorReportPanel } from './DirectorReportPanel'

const REPORT_COLORS: Record<string, string> = { undefined:'#697386', planned:'#8290A3', in_progress:'#4C9BE8', reassessment:'#E4A84F', testing:'#A78BFA', successful:'#35B58A', not_relevant:'#697386', low:'#8290A3', normal:'#4C9BE8', high:'#E4A84F', critical:'#E46D78' }
function formatDuration(seconds: number): string {
  const days=Math.floor(seconds/86400),hours=Math.floor((seconds%86400)/3600),minutes=Math.floor((seconds%3600)/60)
  if(days>0)return `${days} дн. ${hours} ч.`
  if(hours>0)return `${hours} ч. ${minutes} мин.`
  return `${minutes} мин.`
}

const EVENT_LABELS: Record<string, string> = { created:'Создание', updated:'Изменение', status_changed:'Смена статуса', archived:'Архивация', unarchived:'Восстановление', comment_added:'Комментарий', comment_edited:'Изменение комментария' }

function ReportVisualSummary({ tasks, history, chartType }: { tasks?: Task[]; history?: HistoryReportItem[]; chartType?: 'bar'|'donut' }) {
  const groups = tasks ? [
    { title:'Распределение по статусам', items:Object.entries(tasks.reduce<Record<string,number>>((acc,t)=>{acc[t.status]=(acc[t.status]??0)+1;return acc},{})), labels:STATUS_LABELS },
    { title:'Распределение по приоритетам', items:Object.entries(tasks.reduce<Record<string,number>>((acc,t)=>{acc[t.priority]=(acc[t.priority]??0)+1;return acc},{})), labels:PRIORITY_LABELS },
  ] : []
  if (tasks) return <div className="report-visual-grid">{groups.map(group=>{const items=group.items.sort((a,b)=>b[1]-a[1]);const total=Math.max(1,tasks.length);let offset=0;const gradient=items.map(([key,value])=>{const start=offset;offset+=value/total*100;return `${REPORT_COLORS[key]??'#8290A3'} ${start}% ${offset}%`}).join(', ');return <section className="report-visual" key={group.title}><h3>{group.title}</h3>{items.length===0?<p className="muted">Нет данных</p>:chartType?<div className={chartType==='donut'?'report-chart-layout report-donut-layout':'report-chart-layout'}>{chartType==='donut'?<div className="report-donut" style={{background:`conic-gradient(${gradient})`}}><span>{tasks.length}</span></div>:<div className="report-columns">{items.map(([key,value])=><div className="report-column" key={key} title={`${group.labels[key as keyof typeof group.labels]??key}: ${value}`}><b>{value}</b><i style={{height:`${value/Math.max(1,...items.map(([,v])=>v))*100}%`,background:REPORT_COLORS[key]??'#8290A3'}}/><small>{group.labels[key as keyof typeof group.labels]??key}</small></div>)}</div>}<div className="report-chart-legend">{items.map(([key,value])=><div key={key}><i style={{background:REPORT_COLORS[key]??'#8290A3'}}/><span>{group.labels[key as keyof typeof group.labels]??key}</span><b>{value}</b></div>)}</div></div>:items.map(([key,value])=><div className="report-bar-row" key={key}><div><span>{group.labels[key as keyof typeof group.labels]??key}</span><b>{value}</b></div><i><span style={{width:`${value/total*100}%`,background:REPORT_COLORS[key]??'#8290A3'}}/></i></div>)}</section>})}</div>
  if (history) {
    const counts=Object.entries(history.reduce<Record<string,number>>((acc,event)=>{acc[event.event_type]=(acc[event.event_type]??0)+1;return acc},{})).sort((a,b)=>b[1]-a[1])
    const durations=Object.entries(history.reduce<Record<string,number>>((acc,event)=>{
      if(event.status&&event.duration_seconds!==undefined)acc[event.status]=(acc[event.status]??0)+event.duration_seconds
      return acc
    },{})).sort((a,b)=>b[1]-a[1])
    const maxDuration=Math.max(1,...durations.map(([,seconds])=>seconds))
    return <div className="report-visual-grid">
      <section className="report-visual"><h3>Состав событий</h3>{counts.length===0?<p className="muted">Нет событий</p>:counts.map(([key,value])=><div className="report-bar-row" key={key}><div><span>{EVENT_LABELS[key]??key}</span><b>{value}</b></div><i><span style={{width:`${value/Math.max(1,history.length)*100}%`}}/></i></div>)}</section>
      <section className="report-visual"><h3>Время в статусах по событиям отчёта</h3>{durations.length===0?<p className="muted">В выбранной выборке нет переходов со временем</p>:durations.map(([key,seconds])=><div className="report-bar-row" key={key}><div><span>{STATUS_LABELS[key as keyof typeof STATUS_LABELS]??key}</span><b>{formatDuration(seconds)}</b></div><i><span style={{width:`${seconds/maxDuration*100}%`}}/></i></div>)}</section>
    </div>
  }
  return null
}

export function ReportsPage(){
 const [showDirectorReport,setShowDirectorReport]=useState(false)
 const [kind,setKind]=useState<'tasks'|'history'>('tasks')
 const [reportMode,setReportMode]=useState<'dashboard'|'charts'|'list'>('dashboard')
 const [chartType,setChartType]=useState<'bar'|'donut'>('bar')
 const [showParameters,setShowParameters]=useState(false)
 const [status,setStatus]=useState('')
 const [assigned,setAssigned]=useState('')
 const [overdueOnly,setOverdueOnly]=useState(false)
 const [from,setFrom]=useState('');const [to,setTo]=useState('');const [submitted,setSubmitted]=useState<URLSearchParams|null>(null);const [submittedKind,setSubmittedKind]=useState<'tasks'|'history'|null>(null)
 const directory=useQuery({queryKey:['directory'],queryFn:api.directory})
 const tasksReport=useQuery({queryKey:['report-tasks',submitted?.toString()],queryFn:()=>fetchAllTasks(submitted!),enabled:!!submitted&&submittedKind==='tasks'})
 const historyReport=useQuery({queryKey:['report-history',submitted?.toString()],queryFn:()=>fetchAllHistoryReport(submitted!),enabled:!!submitted&&submittedKind==='history'})
 const generatedTasks=tasksReport.data?.filter(t=>!t.archived_at)??[]
 const generatedHistory=historyReport.data??[]
 function generate(e:FormEvent){
  e.preventDefault();const p=new URLSearchParams();const endDate=to||toLocalDate(new Date())
  if(kind==='tasks'){
   p.set('type','standard');if(status)p.set('status',status);if(assigned)p.set('assigned_to',assigned);if(overdueOnly)p.set('overdue_only','true')
   if(from)p.set('created_from',from);if(to)p.set('created_to',endDate)
  }else{
   if(assigned)p.set('actor_id',assigned)
   if(from)p.set('from',from);if(to)p.set('to',endDate)
  }
  setSubmitted(p);setSubmittedKind(kind)
 }
 const loading=submittedKind==='tasks'?tasksReport.isLoading:historyReport.isLoading
 const error=submittedKind==='tasks'?tasksReport.error:historyReport.error
 return <div className="page-stack"><PageHeading title="Отчёты" subtitle="Готовые выборки по задачам и системным событиям"/><div className="report-director-entry"><button type="button" className="button primary" onClick={()=>setShowDirectorReport(value=>!value)}>{showDirectorReport?'Закрыть месячный отчёт':'Создать месячный отчёт'}</button></div>{showDirectorReport&&createPortal(<div className="modal-backdrop report-director-backdrop" onMouseDown={event=>{if(event.target===event.currentTarget)setShowDirectorReport(false)}}><section className="report-director-modal create-dialog task-form-dialog" role="dialog" aria-modal="true" aria-labelledby="director-report-title"><header className="dialog-header"><div><div className="eyebrow">ОТЧЁТЫ КОМАНДЫ</div><h2 id="director-report-title">Месячный отчёт</h2></div><button type="button" className="icon-btn" onClick={()=>setShowDirectorReport(false)} aria-label="Закрыть">×</button></header><div className="director-report-dialog-body" onWheel={event=>{const body=event.currentTarget;const nested=(event.target as HTMLElement).closest<HTMLElement>('.notes-rich-editor .tiptap');if(nested){const atTop=nested.scrollTop<=0,atBottom=nested.scrollTop+nested.clientHeight>=nested.scrollHeight-1;if((event.deltaY<0&&!atTop)||(event.deltaY>0&&!atBottom))return}if(body.scrollHeight>body.clientHeight){body.scrollTop+=event.deltaY;event.preventDefault()}}}><DirectorReportPanel onPrint={()=>{const printNode=document.querySelector('.director-report-browser-print');if(!printNode)return;const html=printNode.outerHTML;const popup=window.open('','_blank','width=1000,height=800');if(!popup)return;popup.document.open();popup.document.write('<!doctype html><html><head><title>Месячный отчёт</title><style>body{font:14px/1.5 Arial,sans-serif;color:#111;padding:24px}h1{font-size:22px}h2{font-size:18px}h3{font-size:15px}ul,ol{padding-left:24px}.note-md-checklist{list-style:disc;padding-left:24px}.note-md-check{margin:4px 0}.note-md-check input{display:none}</style></head><body>'+html+'</body></html>');popup.document.close();popup.focus();popup.setTimeout(()=>popup.print(),300)}}/></div></section></div>,document.body)}
 <div className="template-grid">{[['Все задачи за период','Список задач, созданных за выбранный период'],['Просроченные задачи','Активные задачи с истёкшим сроком'],['Работа сотрудников','Задачи, назначенные выбранному сотруднику'],['История изменений','Кто, когда и какие поля изменил']].map(([t,d])=><button type="button" className="template-card" key={t} onClick={()=>{const history=t.startsWith('История');setKind(history?'history':'tasks');setStatus('');setAssigned('');setOverdueOnly(t.startsWith('Просроченные'));setFrom('');setTo('');setSubmitted(null);setSubmittedKind(null);setShowParameters(true)}}><span className="template-icon"><Activity size={18}/></span><b>{t}</b><small>{d}</small></button>)}</div>
 {showParameters&&<form className="panel report-builder" onSubmit={generate}><div className="panel-heading"><div><h2>Параметры отчёта</h2><p className="muted">Укажите даты и при необходимости выберите сотрудника или статус.</p></div></div>
 <div className="builder-grid">
 <label>Статус<select disabled={kind==='history'} value={status} onChange={e=>setStatus(e.target.value)}><option value="">Любой статус</option>{STATUSES.map(s=><option key={s} value={s}>{STATUS_LABELS[s]}</option>)}</select></label>
 <label>{kind==='history'?'Сотрудник':'Исполнитель'}<select value={assigned} onChange={e=>setAssigned(e.target.value)}><option value="">Все сотрудники</option>{directory.data?.items.map(u=><option key={u.id} value={u.id}>{u.first_name} {u.last_name}</option>)}</select></label>
 {kind==='tasks'&&<label className="report-overdue"><span><input type="checkbox" checked={overdueOnly} onChange={e=>setOverdueOnly(e.target.checked)}/> Только просроченные</span></label>}
 <label>С даты<DatePicker value={from} onChange={setFrom} /></label><label>По дату<DatePicker value={to} onChange={setTo} /></label></div>
 <button className="button primary" disabled={Boolean(from&&to&&from>to)}>Сформировать отчёт</button></form>}
 {submitted&&submittedKind&&<section className="panel report-results"><div className="report-result-toolbar"><div><h2>Результат отчёта</h2><p className="muted">{loading?'Загрузка…':submittedKind==='tasks'?'Найдено задач: '+generatedTasks.length:'Событий: '+generatedHistory.length}</p></div><div className="report-view-switch" role="group" aria-label="Вид отчёта"><button type="button" className={reportMode==='dashboard'?'button primary':'button secondary'} onClick={()=>setReportMode('dashboard')}>Обзор</button><button type="button" className={reportMode==='charts'?'button primary':'button secondary'} onClick={()=>setReportMode('charts')}>Графики</button><button type="button" className={reportMode==='list'?'button primary':'button secondary'} onClick={()=>setReportMode('list')}>Список</button></div></div>{reportMode==='charts'&&<div className="report-chart-type-row"><label className="report-chart-type">Тип графика<select value={chartType} onChange={e=>setChartType(e.target.value as 'bar'|'donut')}><option value="bar">Столбчатая диаграмма</option><option value="donut">Круговая диаграмма</option></select></label></div>}
 {error&&<p className="form-error">{error.message}</p>}
 {submittedKind==='tasks'&&tasksReport.data&&<>{reportMode==='dashboard'&&<div className="report-kpi-grid"><div><small>Всего задач</small><b>{generatedTasks.length}</b></div><div><small>Активные</small><b>{generatedTasks.filter(t=>!['successful','not_relevant'].includes(t.status)).length}</b></div><div><small>Завершённые</small><b>{generatedTasks.filter(t=>t.status==='successful').length}</b></div><div><small>Просроченные</small><b>{generatedTasks.filter(t=>t.planned_due_date&&t.planned_due_date.slice(0,10)<toLocalDate(new Date())&&!['successful','not_relevant'].includes(t.status)).length}</b></div></div>}{reportMode!=='list'&&<ReportVisualSummary tasks={generatedTasks} chartType={reportMode==='charts'?chartType:undefined}/>}{reportMode!=='charts'&&<div className="table-scroll"><table><thead><tr><th>Задача</th><th>Статус</th><th>Приоритет</th><th>Создана</th><th>Начало работ</th><th>Дедлайн</th></tr></thead><tbody>{generatedTasks.map(t=><tr key={t.id}><td><b>{t.title}</b><span className="table-sub">{t.id.slice(0,8)}</span></td><td>{STATUS_LABELS[t.status]}</td><td><span className={'priority '+priorityClass[t.priority]}><i/>{PRIORITY_LABELS[t.priority]}</span></td><td>{new Date(t.created_at).toLocaleDateString('ru-RU')}</td><td>{t.working_started_date??'—'}</td><td>{t.planned_due_date?.slice(0,10)??'—'}</td></tr>)}</tbody></table>{generatedTasks.length===0&&<div className="empty-state">По заданным параметрам задач нет</div>}</div>}</>}
 {submittedKind==='history'&&historyReport.data&&<>{reportMode==='dashboard'&&<div className="report-kpi-grid"><div><small>Всего событий</small><b>{generatedHistory.length}</b></div><div><small>Создания</small><b>{generatedHistory.filter(h=>h.event_type==='created').length}</b></div><div><small>Изменения статуса</small><b>{generatedHistory.filter(h=>h.event_type==='status_changed').length}</b></div><div><small>Комментарии</small><b>{generatedHistory.filter(h=>h.event_type==='comment_added').length}</b></div></div>}{reportMode!=='list'&&<ReportVisualSummary history={generatedHistory} chartType={chartType}/>}{reportMode!=='charts'&&<div className="table-scroll"><table><thead><tr><th>Дата</th><th>Задача</th><th>Кто</th><th>Событие</th><th>Статус / длительность</th><th>Изменения / причина</th></tr></thead><tbody>{generatedHistory.map(h=><tr key={h.id}><td>{new Date(h.created_at).toLocaleString('ru-RU')}</td><td><b>{h.task_title}</b><span className="table-sub">{h.task_id.slice(0,8)}</span></td><td>{h.actor_first_name} {h.actor_last_name}</td><td>{EVENT_LABELS[h.event_type]??h.event_type}</td><td>{h.status?STATUS_LABELS[h.status as keyof typeof STATUS_LABELS]??h.status:'—'}{h.duration_seconds!==undefined&&<span className="table-sub">{formatDuration(h.duration_seconds)}</span>}</td><td><span>{h.old_value||''}{h.old_value&&h.new_value?' → ':''}{h.new_value||''}</span>{h.reason&&<span className="table-sub">{h.reason}</span>}</td></tr>)}</tbody></table>{generatedHistory.length===0&&<div className="empty-state">Событий не найдено</div>}</div>}</>}
 </section>}
 </div>
}
