import {AppSelect} from '../../shared/ui/AppSelect'
import {modalExitDelay} from '../../shared/lib/motion'
import {NotesRichEditor} from '../notes/NotesRichEditor'
import {NoteBody} from '../notes/NotesWindowHost'
import { useMemo, useState, type FormEvent } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CalendarClock, MoreHorizontal, Plus, RotateCcw, X, AlertTriangle } from 'lucide-react'
import { api } from '../../api'
import type { User, RecurringOccurrence, TaskStatus } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'
import { DatePicker } from '../../shared/ui/DatePicker'

function localToday(){const d=new Date();return [d.getFullYear(),String(d.getMonth()+1).padStart(2,'0'),String(d.getDate()).padStart(2,'0')].join('-')}

function ReopenReason({busy,onConfirm,onCancel}:{busy:boolean;onConfirm:(reason:string)=>void;onCancel:()=>void}){
 const [reason,setReason]=useState('')
 return <div className="recurring-reopen-reason"><label>Причина повторного открытия<input autoFocus maxLength={500} value={reason} onChange={event=>setReason(event.target.value)} placeholder="Например, отметили выполнение по ошибке"/></label><div><button type="button" className="button secondary small" onClick={onCancel}>Отмена</button><button type="button" className="button primary small" disabled={!reason.trim()||busy} onClick={()=>onConfirm(reason.trim())}>Подтвердить</button></div></div>
}

function OccurrenceRow({occurrence,onOpen,onContinue,onSkip}:{occurrence:RecurringOccurrence;onOpen:(id:string)=>void;onContinue:()=>void;onSkip:()=>void}){
 const qc=useQueryClient()
 const [reasonOpen,setReasonOpen]=useState(false)
 const task=useQuery({queryKey:['task',occurrence.task_id],queryFn:()=>api.task(occurrence.task_id)})
 const complete=useMutation({
  mutationFn:async({checked,reason}:{checked:boolean;reason?:string})=>{
   const current=task.data
   if(!current)throw new Error('Задача ещё загружается.')
   if(checked){
    const steps:TaskStatus[]=current.status==='planned'?['in_progress','testing','successful']:current.status==='reassessment'?['in_progress','testing','successful']:current.status==='in_progress'?['testing','successful']:current.status==='testing'?['successful']:[]
    for(const next of steps)await api.transition(current.id,next)
   }else if(current.status==='successful'){await api.transition(current.id,'in_progress',reason??'')}
   return api.task(current.id)
  },
  onSuccess:updated=>{setReasonOpen(false);qc.setQueryData(['task',occurrence.task_id],updated);qc.invalidateQueries({queryKey:['tasks']});qc.invalidateQueries({queryKey:['recurring-occurrences',occurrence.series_id]})},onError:()=>{qc.invalidateQueries({queryKey:['task',occurrence.task_id]})}
 })
 const canToggle=occurrence.continuation==='pending'&&Boolean(task.data)&&['planned','in_progress','reassessment','testing','successful'].includes(task.data?.status??'')
 return <div className="occurrence-row">
  <div className="occurrence-period"><b>Период {occurrence.period_number}</b><small>{new Date(occurrence.period_start).toLocaleDateString('ru-RU')} — {new Date(occurrence.period_due).toLocaleDateString('ru-RU')}</small></div>
  <label className="occurrence-complete"><input type="checkbox" checked={task.data?.status==='successful'} disabled={!canToggle||complete.isPending||task.isLoading} onChange={event=>{if(event.target.checked)complete.mutate({checked:true});else setReasonOpen(true)}}/><span>Выполнено</span></label>
  <button type="button" className="text-button" onClick={()=>onOpen(occurrence.task_id)}>Открыть задачу</button>
  <span className="muted">{occurrence.continuation==='pending'?'Ожидает решения':occurrence.continuation==='continued'?'Продолжен':'Пропущен'}</span>
  {occurrence.continuation==='pending'&&<><button className="text-button" disabled={task.data?.status!=='successful'} onClick={onContinue}>Продолжить</button><button className="text-button" disabled={!["successful","not_relevant"].includes(task.data?.status??"")} onClick={onSkip}>Пропустить</button></>}
  {reasonOpen&&<ReopenReason busy={complete.isPending} onCancel={()=>setReasonOpen(false)} onConfirm={reason=>complete.mutate({checked:false,reason})}/>}
  {complete.error&&<small className="form-error">{complete.error.message}</small>}
 </div>
}


function UpcomingCompletion({seriesId}:{seriesId:string}){
 const qc=useQueryClient()
 const [reasonOpen,setReasonOpen]=useState(false)
 const occurrences=useQuery({queryKey:['recurring-occurrences',seriesId],queryFn:()=>api.recurringOccurrences(seriesId)})
 const occurrence=occurrences.data?.items.find(item=>item.continuation==='pending')??occurrences.data?.items[0]
 const task=useQuery({queryKey:['task',occurrence?.task_id],queryFn:()=>api.task(occurrence!.task_id),enabled:Boolean(occurrence)})
 const complete=useMutation({
  mutationFn:async({checked,reason}:{checked:boolean;reason?:string})=>{
   if(!task.data)throw new Error('Задача ещё не создана.')
   const current=task.data
   if(checked){
    const steps:TaskStatus[]=current.status==='planned'?['in_progress','testing','successful']:current.status==='reassessment'?['in_progress','testing','successful']:current.status==='in_progress'?['testing','successful']:current.status==='testing'?['successful']:[]
    for(const next of steps)await api.transition(current.id,next)
   }else if(current.status==='successful')await api.transition(current.id,'in_progress',reason??'')
   return api.task(current.id)
  },
  onSuccess:updated=>{setReasonOpen(false);qc.setQueryData(['task',updated.id],updated);qc.invalidateQueries({queryKey:['tasks']});qc.invalidateQueries({queryKey:['recurring-occurrences',seriesId]})},
  onError:()=>{if(occurrence)qc.invalidateQueries({queryKey:['task',occurrence.task_id]})}
 })
 const enabled=Boolean(occurrence&&occurrence.continuation==='pending'&&task.data&&['planned','in_progress','reassessment','testing','successful'].includes(task.data.status))
 return <><label className="recurring-completion" title={occurrence?'Отметить выполнение текущего периода':'Задача периода ещё не сформирована'}>
  <input type="checkbox" checked={task.data?.status==='successful'} disabled={!enabled||complete.isPending||task.isLoading||occurrences.isLoading} onChange={event=>{if(event.target.checked)complete.mutate({checked:true});else setReasonOpen(true)}}/>
  <span>{task.data?.status==='successful'?'Выполнено':occurrence?'Отметить выполнение':'Задача периода ещё не создана'}</span>
 </label>{reasonOpen&&<ReopenReason busy={complete.isPending} onCancel={()=>setReasonOpen(false)} onConfirm={reason=>complete.mutate({checked:false,reason})}/>}
 {complete.error&&<small className="form-error">{complete.error.message}</small>}</>
}

export function RecurringPage({user,onOpenTask}:{user:User;onOpenTask:(id:string)=>void}) {
 const qc=useQueryClient()
 const [searchParams,setSearchParams]=useSearchParams()
 const globalQuery=searchParams.get('search')??''
 const [createOpen,setCreateOpen]=useState(false)
 const [createClosing,setCreateClosing]=useState(false)
 const closeCreate=()=>{if(createClosing)return;setCreateClosing(true);window.setTimeout(()=>{setCreateOpen(false);setCreateClosing(false);setEditing(null)},modalExitDelay())}
 const [openMenuId,setOpenMenuId]=useState<string|null>(null)
 const [editing,setEditing]=useState<string|null>(null)
 const [reminderDays,setReminderDays]=useState(1)
 const [commentText,setCommentText]=useState('')
 const [selected,setSelected]=useState<string|null>(null)
 const [title,setTitle]=useState('')
 const [description,setDescription]=useState('')
 const [intervalValue,setIntervalValue]=useState(1)
 const [intervalUnit,setIntervalUnit]=useState<'day'|'week'|'month'|'year'>('month')
 const [nextDue,setNextDue]=useState(localToday())
 const [assignees,setAssignees]=useState<string[]>([user.id])
 const directory=useQuery({queryKey:['directory'],queryFn:api.directory})
 const series=useQuery({queryKey:['recurring'],queryFn:api.recurring})
 const filteredSeries=useMemo(()=>series.data?.items.filter(item=>!globalQuery||`${item.title} ${item.description}`.toLocaleLowerCase('ru').includes(globalQuery.toLocaleLowerCase('ru')))??[],[series.data,globalQuery])
 const occurrences=useQuery({queryKey:['recurring-occurrences',selected],queryFn:()=>api.recurringOccurrences(selected!),enabled:!!selected})
 const comments=useQuery({queryKey:['recurring-comments',selected],queryFn:()=>api.recurringComments(selected!),enabled:!!selected})
 const create=useMutation({mutationFn:()=>{const payload={title,description,responsible_id:user.id,interval_value:intervalValue,interval_unit:intervalUnit,next_due_date:nextDue,assignee_ids:assignees,reminder_days_before:reminderDays};return editing?api.updateRecurring(editing,payload):api.createRecurring(payload)},onSuccess:()=>{closeCreate();setTitle('');setDescription('');setAssignees([user.id]);setNextDue(localToday());setReminderDays(1);qc.invalidateQueries({queryKey:['recurring']})}})
 const addComment=useMutation({mutationFn:()=>api.addRecurringComment(selected!,commentText),onSuccess:()=>{setCommentText('');qc.invalidateQueries({queryKey:['recurring-comments',selected]})}})
 const changeStatus=useMutation({mutationFn:({id,status}:{id:string;status:string})=>api.updateRecurringStatus(id,status),onSuccess:()=>qc.invalidateQueries({queryKey:['recurring']})})
 const decide=useMutation({mutationFn:({id,decision}:{id:string;decision:string})=>api.decideContinuation(id,decision),onSuccess:()=>qc.invalidateQueries({queryKey:['recurring-occurrences',selected]})})
 const unitLabels={day:'дн.',week:'нед.',month:'мес.',year:'г.'}
 return <div className="page-stack">
  <PageHeading title="Повторяющиеся задачи" subtitle="Регулярные напоминания: счета, продления и другие повторяющиеся дела" action={<button className="button primary" onClick={()=>{if(createOpen){closeCreate();return}setCreateClosing(false);setEditing(null);setTitle('');setDescription('');setAssignees([user.id]);setNextDue(localToday());setReminderDays(1);setCreateOpen(true)}}><Plus size={16}/>Создать напоминание</button>}/>
  {createOpen&&<div className={"modal-backdrop recurring-modal-backdrop"+(createClosing?" closing":"")} onMouseDown={e=>{if(e.target===e.currentTarget)closeCreate()}}><form className={"create-dialog recurring-create"+(createClosing?" closing":"")} onSubmit={(e:FormEvent)=>{e.preventDefault();if(nextDue<localToday())return;create.mutate()}}>
   <div className="dialog-header"><div><div className="eyebrow">РЕГУЛЯРНОЕ НАПОМИНАНИЕ</div><h2>{editing?'Редактирование серии':'Новое напоминание'}</h2></div><button type="button" className="icon-btn" onClick={closeCreate} aria-label="Закрыть"><X size={18}/></button></div>
   <div className="builder-grid">
    <label>Название<input required maxLength={255} value={title} onChange={e=>setTitle(e.target.value)}/></label>
    <label>Когда нужно выполнить<DatePicker value={nextDue} min={localToday()} onChange={setNextDue} /><small>Дата выполнения следующего повторения. Прошедшую дату выбрать нельзя.</small></label>
    <label>Повторять каждые<input type="number" min={1} max={365} value={intervalValue} onChange={e=>setIntervalValue(Number(e.target.value))}/></label>
    <label>Интервал<AppSelect value={intervalUnit} onChange={e=>setIntervalUnit(e.target.value as typeof intervalUnit)}><option value="day">Дней</option><option value="week">Недель</option><option value="month">Месяцев</option><option value="year">Лет</option></AppSelect></label>
    <label>Напомнить заранее<AppSelect value={reminderDays} onChange={e=>setReminderDays(Number(e.target.value))}><option value={0}>В день срока</option><option value={1}>За 1 день</option><option value={2}>За 2 дня</option><option value={3}>За 3 дня</option><option value={7}>За неделю</option><option value={14}>За 2 недели</option><option value={30}>За 30 дней</option></AppSelect></label><div className="span-all recurring-description-editor"><b>Описание</b><NotesRichEditor value={description} onChange={value=>setDescription(value.slice(0,50000))}/></div>
    <div className="span-all recurring-assignee-field"><b>Кому назначить напоминание</b><small>Выберите сотрудников, которые должны получать напоминания.</small><div className="recurring-assignee-list">{directory.data?.items.map(u=><label key={u.id} className="recurring-assignee-option"><input type="checkbox" checked={assignees.includes(u.id)} onChange={()=>setAssignees(old=>old.includes(u.id)?old.filter(id=>id!==u.id):[...old,u.id])}/><span className="avatar small-avatar">{u.first_name?.[0]}{u.last_name?.[0]}</span><span>{u.first_name} {u.last_name}</span></label>)}</div></div>
   </div>
   {nextDue&&nextDue<localToday()&&<p className="form-error"><AlertTriangle size={14}/> Дата следующего выполнения не может быть в прошлом.</p>}{create.error&&<p className="form-error">{create.error.message}</p>}
   <div className="dialog-footer"><button type="button" className="button secondary" onClick={closeCreate}>Отмена</button><button className="button primary" disabled={!title.trim()||!nextDue||nextDue<localToday()||create.isPending}>{editing?'Сохранить изменения':'Создать напоминание'}</button></div>
  </form></div>}
  <label className="search-field recurring-search"><CalendarClock size={15}/><input aria-label="Поиск повторяющихся задач" placeholder="Поиск по сериям…" value={globalQuery} onChange={event=>setSearchParams(event.target.value?{search:event.target.value}:{})}/>{globalQuery&&<button type="button" onClick={()=>setSearchParams({})} aria-label="Очистить поиск"><X size={14}/></button>}</label>
  {series.isLoading&&<div className="empty-state">Загружаем серии…</div>}
  {series.error&&<div className="empty-state error-state">Не удалось загрузить повторяющиеся задачи</div>}
  <section className="recurring-list">{filteredSeries.map(s=><article className="panel recurring-card" key={s.id}>
   <div className="recurring-card-main"><button type="button" className="recurring-card-open" onClick={()=>{void api.recurringOccurrences(s.id).then(result=>{const occurrence=result.items.find(o=>o.continuation==='pending')??result.items[0];if(occurrence)onOpenTask(occurrence.task_id);else setSelected(s.id)}).catch(()=>setSelected(s.id))}}><span className="template-icon"><CalendarClock size={18}/></span><div className="recurring-card-content"><h2>{s.title}</h2><p>{s.description?s.description.replace(/\[\[(?:task|person|request|note|meeting):[^|\]]+\|([^\]]+)\]\]/gi,'$1'):'Без описания'}</p></div></button><div className="recurring-card-details"><div className="recurring-due"><small>Следующее выполнение</small><b className={s.next_due_date.slice(0,10)<localToday()?'recurring-overdue':''}>{new Date(s.next_due_date).toLocaleDateString('ru-RU')}</b><UpcomingCompletion seriesId={s.id}/></div><div className="recurring-assignees"><small>Ответственные</small><span>{s.assignee_ids.map(id=>{const person=directory.data?.items.find(u=>u.id===id);return <i className="assignee-chip" key={id}>{person?person.first_name+' '+person.last_name:'Сотрудник'}</i>})}</span></div><div className="recurring-interval"><small>Периодичность</small><b>Каждые {s.interval_value} {unitLabels[s.interval_unit]}</b></div></div></div>
   <div className="recurring-actions"><span className={'role-pill status-'+s.status}>{s.status==='active'?'Активна':s.status==='paused'?'Приостановлена':'Остановлена'}</span><button className="button secondary" onClick={()=>setSelected(selected===s.id?null:s.id)}><RotateCcw size={15}/>Периоды</button><div className="series-menu-wrap"><button type="button" className="icon-btn" aria-label="Действия с серией" aria-haspopup="menu" aria-expanded={openMenuId===s.id} onClick={()=>setOpenMenuId(openMenuId===s.id?null:s.id)}><MoreHorizontal size={18}/></button>{openMenuId===s.id&&<div className="series-context-menu" role="menu"><button type="button" role="menuitem" onClick={()=>{setEditing(s.id);setTitle(s.title);setDescription(s.description);setIntervalValue(s.interval_value);setIntervalUnit(s.interval_unit);setNextDue(s.next_due_date.slice(0,10));setAssignees(s.assignee_ids);setReminderDays(s.reminder_days_before);setCreateClosing(false);setCreateOpen(true);setOpenMenuId(null)}}>Редактировать серию</button>{s.status==='active'?<button type="button" role="menuitem" onClick={()=>{changeStatus.mutate({id:s.id,status:'paused'});setOpenMenuId(null)}}>Приостановить</button>:s.status==='paused'?<button type="button" role="menuitem" onClick={()=>{changeStatus.mutate({id:s.id,status:'active'});setOpenMenuId(null)}}>Возобновить</button>:null}{s.status!=='stopped'&&<button type="button" role="menuitem" className="danger" onClick={()=>{changeStatus.mutate({id:s.id,status:'stopped'});setOpenMenuId(null)}}>Остановить серию</button>}</div>}</div></div>
   {selected===s.id&&<div className="occurrence-list">{s.description&&<NoteBody content={s.description} onOpen={(kind,id)=>window.dispatchEvent(new CustomEvent('defitracker:open-'+kind,{detail:{id}}))}/>}<section className="series-comments"><h3>Комментарии к серии</h3>{comments.data?.items.map(c=><article className="comment-item" key={c.id}><NoteBody content={c.content} onOpen={(kind,id)=>window.dispatchEvent(new CustomEvent('defitracker:open-'+kind,{detail:{id}}))}/><small>{new Date(c.created_at).toLocaleString('ru-RU')}</small></article>)}<form onSubmit={e=>{e.preventDefault();if(commentText.trim())addComment.mutate()}}><NotesRichEditor value={commentText} onChange={value=>setCommentText(value.slice(0,10000))}/><button className="button secondary" disabled={!commentText.trim()||addComment.isPending}>Добавить комментарий</button></form></section>{occurrences.data?.items.map(o=><OccurrenceRow key={o.id} occurrence={o} onOpen={onOpenTask} onContinue={()=>decide.mutate({id:o.id,decision:'continued'})} onSkip={()=>decide.mutate({id:o.id,decision:'skipped'})}/> )}</div>}
  </article>)}{!series.isLoading&&filteredSeries.length===0&&<div className="empty-state">Повторяющиеся задачи не найдены.</div>}</section>
 </div>
}
