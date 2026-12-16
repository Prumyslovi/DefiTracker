import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { api } from '../../api'
import { PRIORITY_LABELS, STATUS_LABELS, type Priority, type TaskStatus } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'

export function AnalyticsPage(){
 const [range,setRange]=useState(30);const [employee,setEmployee]=useState('')
 const directory=useQuery({queryKey:['directory'],queryFn:api.directory})
 const to=new Date();const from=new Date();from.setDate(from.getDate()-range+1)
 const q=useQuery({queryKey:['dashboard',range,employee],queryFn:()=>api.dashboard(from.toISOString().slice(0,10),to.toISOString().slice(0,10),employee)})
 const d=q.data
 const trendMax=Math.max(1,...(d?.trend??[]).flatMap(p=>[p.created,p.completed]))
 const loadMax=Math.max(1,...(d?.employee_load??[]).map(x=>x.open_tasks))
 return <div className="page-stack"><PageHeading title="Аналитика" subtitle="Состояние команды и динамика за период"/><div className="heading-controls"><select aria-label="Сотрудник" value={employee} onChange={e=>setEmployee(e.target.value)}><option value="">Вся команда</option>{directory.data?.items.map(u=><option key={u.id} value={u.id}>{u.first_name} {u.last_name}</option>)}</select><select aria-label="Период" value={range} onChange={e=>setRange(Number(e.target.value))}><option value={7}>7 дней</option><option value={30}>30 дней</option><option value={90}>90 дней</option><option value={365}>Год</option></select></div>
 {q.isLoading?<div className="empty-state">Загружаем аналитику…</div>:q.error?<div className="empty-state error-state">Не удалось загрузить аналитику</div>:d&&<>
 <div className="kpi-grid">{[['Открытые задачи',d.open_tasks],['Завершено за период',d.completed_in_period],['Просрочено',d.overdue_tasks],['Создано за период',d.created_in_period]].map(([l,v])=><div className="kpi-card" key={String(l)}><small>{l}</small><strong>{v}</strong></div>)}</div>
 <section className="panel"><div className="panel-heading"><h2>Динамика задач</h2><div className="chart-legend"><span><i className="legend-created"/>Создано</span><span><i className="legend-completed"/>Завершено</span></div></div><div className="trend-scroll"><div className="trend-chart">{d.trend.map(p=><div className="trend-day" key={p.date} title={p.date+': создано '+p.created+', завершено '+p.completed}><div className="trend-bars"><i className="created-bar" style={{height:(p.created/trendMax*100)+'%'}}/><i className="completed-bar" style={{height:(p.completed/trendMax*100)+'%'}}/></div><small>{p.date.slice(8)}</small></div>)}</div></div></section>
 <div className="analytics-grid"><section className="panel"><h2>Распределение по статусам</h2>{Object.entries(d.by_status).map(([s,n])=><div className="metric-bar" key={s}><div><span>{STATUS_LABELS[s as TaskStatus]??s}</span><b>{n}</b></div><i style={{width:(n/Math.max(1,...Object.values(d.by_status))*100)+'%'}}/></div>)}</section><section className="panel"><h2>Приоритеты</h2>{Object.entries(d.by_priority).map(([s,n])=><div className="metric-bar" key={s}><div><span>{PRIORITY_LABELS[s as Priority]??s}</span><b>{n}</b></div><i style={{width:(n/Math.max(1,...Object.values(d.by_priority))*100)+'%'}}/></div>)}</section></div>
 <section className="panel"><h2>Нагрузка сотрудников</h2><div className="load-list">{d.employee_load.map(u=><div className="load-row" key={u.user_id}><span>{u.first_name} {u.last_name}</span><div className="load-track"><i style={{width:(u.open_tasks/loadMax*100)+'%'}}/></div><b>{u.open_tasks}</b><small>{u.overdue_tasks} просрочено</small></div>)}</div></section>
 <p className="muted">Средняя длительность завершённого цикла: {d.average_cycle_hours.toFixed(1)} ч. Показатели нагрузки отражают текущие назначенные задачи; созданные и завершённые — выбранный период.</p>
 </>}</div>
}
