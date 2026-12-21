import { useMemo, useState, type FormEvent } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CalendarClock, Pause, Play, Plus, RotateCcw, StopCircle, X } from 'lucide-react'
import { api } from '../../api'
import type { User } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'

export function RecurringPage({user}:{user:User}) {
 const qc=useQueryClient()
 const [searchParams,setSearchParams]=useSearchParams()
 const globalQuery=searchParams.get('search')??''
 const [createOpen,setCreateOpen]=useState(false)
 const [selected,setSelected]=useState<string|null>(null)
 const [title,setTitle]=useState('')
 const [description,setDescription]=useState('')
 const [intervalValue,setIntervalValue]=useState(1)
 const [intervalUnit,setIntervalUnit]=useState<'day'|'week'|'month'|'year'>('month')
 const [nextDue,setNextDue]=useState('')
 const [assignees,setAssignees]=useState<string[]>([])
 const directory=useQuery({queryKey:['directory'],queryFn:api.directory})
 const series=useQuery({queryKey:['recurring'],queryFn:api.recurring})
 const filteredSeries=useMemo(()=>series.data?.items.filter(item=>!globalQuery||`${item.title} ${item.description}`.toLocaleLowerCase('ru').includes(globalQuery.toLocaleLowerCase('ru')))??[],[series.data,globalQuery])
 const occurrences=useQuery({queryKey:['recurring-occurrences',selected],queryFn:()=>api.recurringOccurrences(selected!),enabled:!!selected})
 const create=useMutation({mutationFn:()=>api.createRecurring({title,description,responsible_id:user.id,interval_value:intervalValue,interval_unit:intervalUnit,next_due_date:nextDue,assignee_ids:assignees}),onSuccess:()=>{setCreateOpen(false);setTitle('');setDescription('');setAssignees([]);qc.invalidateQueries({queryKey:['recurring']})}})
 const changeStatus=useMutation({mutationFn:({id,status}:{id:string;status:string})=>api.updateRecurringStatus(id,status),onSuccess:()=>qc.invalidateQueries({queryKey:['recurring']})})
 const decide=useMutation({mutationFn:({id,decision}:{id:string;decision:string})=>api.decideContinuation(id,decision),onSuccess:()=>qc.invalidateQueries({queryKey:['recurring-occurrences',selected]})})
 const unitLabels={day:'дн.',week:'нед.',month:'мес.',year:'г.'}
 return <div className="page-stack">
  <PageHeading title="Повторяющиеся задачи" subtitle="Регулярные процессы и история периодов" action={<button className="button primary" onClick={()=>setCreateOpen(v=>!v)}><Plus size={16}/>Создать серию</button>}/>
  {createOpen&&<form className="panel recurring-create" onSubmit={(e:FormEvent)=>{e.preventDefault();create.mutate()}}>
   <div className="panel-heading"><h2>Новая серия</h2><button type="button" className="icon-btn" onClick={()=>setCreateOpen(false)} aria-label="Закрыть"><X size={18}/></button></div>
   <div className="builder-grid">
    <label>Название<input required maxLength={255} value={title} onChange={e=>setTitle(e.target.value)}/></label>
    <label>Следующий срок<input type="date" required value={nextDue} onChange={e=>setNextDue(e.target.value)}/></label>
    <label>Периодичность<input type="number" min={1} max={365} value={intervalValue} onChange={e=>setIntervalValue(Number(e.target.value))}/></label>
    <label>Единица<select value={intervalUnit} onChange={e=>setIntervalUnit(e.target.value as typeof intervalUnit)}><option value="day">Дни</option><option value="week">Недели</option><option value="month">Месяцы</option><option value="year">Годы</option></select></label>
    <label className="span-all">Описание<textarea rows={3} value={description} onChange={e=>setDescription(e.target.value)}/></label>
    <label className="span-all">Уведомляемые участники<select multiple value={assignees} onChange={e=>setAssignees(Array.from(e.currentTarget.selectedOptions).map(o=>o.value))}>{directory.data?.items.map(u=><option key={u.id} value={u.id}>{u.first_name} {u.last_name}</option>)}</select></label>
   </div>
   {create.error&&<p className="form-error">{create.error.message}</p>}
   <div className="dialog-footer"><button type="button" className="button secondary" onClick={()=>setCreateOpen(false)}>Отмена</button><button className="button primary" disabled={!title.trim()||!nextDue||create.isPending}>Создать серию</button></div>
  </form>}
  <label className="search-field recurring-search"><CalendarClock size={15}/><input aria-label="Поиск повторяющихся задач" placeholder="Поиск по сериям…" value={globalQuery} onChange={event=>setSearchParams(event.target.value?{search:event.target.value}:{})}/>{globalQuery&&<button type="button" onClick={()=>setSearchParams({})} aria-label="Очистить поиск"><X size={14}/></button>}</label>
  {series.isLoading&&<div className="empty-state">Загружаем серии…</div>}
  {series.error&&<div className="empty-state error-state">Не удалось загрузить повторяющиеся задачи</div>}
  <section className="recurring-list">{filteredSeries.map(s=><article className="panel recurring-card" key={s.id}>
   <div className="recurring-card-main"><span className="template-icon"><CalendarClock size={18}/></span><div><h2>{s.title}</h2><p>{s.description||'Без описания'}</p><small>Следующий срок: {new Date(s.next_due_date).toLocaleDateString('ru-RU')} · Каждые {s.interval_value} {unitLabels[s.interval_unit]}</small></div></div>
   <div className="recurring-actions"><span className={'role-pill status-'+s.status}>{s.status==='active'?'Активна':s.status==='paused'?'Приостановлена':'Остановлена'}</span><button className="button secondary" onClick={()=>setSelected(selected===s.id?null:s.id)}><RotateCcw size={15}/>Периоды</button>{s.status==='active'?<button className="icon-btn" title="Приостановить" onClick={()=>changeStatus.mutate({id:s.id,status:'paused'})}><Pause size={17}/></button>:s.status==='paused'?<button className="icon-btn" title="Возобновить" onClick={()=>changeStatus.mutate({id:s.id,status:'active'})}><Play size={17}/></button>:null}{s.status!=='stopped'&&<button className="icon-btn danger-ghost" title="Остановить" onClick={()=>changeStatus.mutate({id:s.id,status:'stopped'})}><StopCircle size={17}/></button>}</div>
   {selected===s.id&&<div className="occurrence-list">{occurrences.data?.items.map(o=><div className="occurrence-row" key={o.id}><div><b>Период {o.period_number}</b><small>{new Date(o.period_start).toLocaleDateString('ru-RU')} — {new Date(o.period_due).toLocaleDateString('ru-RU')}</small></div><span className="muted">{o.continuation==='pending'?'Ожидает решения':o.continuation==='continued'?'Продолжен':'Пропущен'}</span>{o.continuation==='pending'&&<><button className="text-button" onClick={()=>decide.mutate({id:o.id,decision:'continued'})}>Продолжить</button><button className="text-button" onClick={()=>decide.mutate({id:o.id,decision:'skipped'})}>Пропустить</button></>}</div>)}</div>}
  </article>)}{!series.isLoading&&filteredSeries.length===0&&<div className="empty-state">Повторяющиеся задачи не найдены.</div>}</section>
 </div>
}
