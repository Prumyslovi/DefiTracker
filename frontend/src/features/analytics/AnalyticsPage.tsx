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
 return <div className="page-stack"><PageHeading title="Аналитика" subtitle="Состояние команды и динамика за период"/><div className="heading-controls"><select aria-label="Сотрудник" value={employee} onChange={e=>setEmployee(e.target.value)}><option value="">Вся команда</option>{directory.data?.items.map(u=><option key={u.id} value={u.id}>{u.first_name} {u.last_name}</option>)}</select><select aria-label="Период" value={range} onChange={e=>setRange(Number(e.target.value))}><option value={7}>7 дней</option><option value={30}>30 дней</option><option value={90}>90 дней</option><option value={365}>Год</option></select></div>{q.isLoading?<div className="empty-state">Загружаем аналитику…</div>:q.error?<div className="empty-state error-state">Не удалось загрузить аналитику</div>:d&&<><div className="kpi-grid">{[['Открытые задачи',d.open_tasks],['Завершено за период',d.completed_in_period],['Просрочено',d.overdue_tasks],['Создано за период',d.created_in_period]].map(([l,v])=><div className="kpi-card" key={String(l)}><small>{l}</small><strong>{v}</strong></div>)}</div><div className="analytics-grid"><section className="panel"><h2>Распределение по статусам</h2>{Object.entries(d.by_status).map(([s,n])=><div className="metric-note" key={s}><span>{STATUS_LABELS[s as TaskStatus]??s}</span><strong>{n}</strong></div>)}</section><section className="panel"><h2>Приоритеты</h2>{Object.entries(d.by_priority).map(([s,n])=><div className="metric-note" key={s}><span>{PRIORITY_LABELS[s as Priority]??s}</span><strong>{n}</strong></div>)}</section></div><p className="muted">Средняя длительность завершённого цикла: {d.average_cycle_hours.toFixed(1)} ч. Нагрузка по сотруднику учитывает назначенные ему задачи.</p></>}</div>
}
