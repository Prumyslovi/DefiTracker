import {useEffect,useMemo,useState} from 'react'
import './DirectorReportPanel.css'
import {createPortal} from 'react-dom'
import {useMutation,useQuery,useQueryClient} from '@tanstack/react-query'
import {Printer,Save} from 'lucide-react'
import {api,fetchAllTasks} from '../../api'
import {type MonthlyReportTask,type Task,type TaskStatus} from '../../types'
import {NotesRichEditor} from '../notes/NotesRichEditor'
import {toLocalDate} from '../../shared/lib/date'
import {MonthPicker} from '../../shared/ui/MonthPicker'

const MAX_REPORT_CHARACTERS=100000
const REPORT_STATUSES:TaskStatus[]=['successful','testing','planned','in_progress']
const REPORT_STATUS_TITLES:Record<TaskStatus,string>={successful:'Выполненные работы',testing:'На тестировании (работа выполнена)',planned:'Планирование',in_progress:'В работе',reassessment:'Переоценка',not_relevant:'Неактуально'}

function buildDirectorReport(month:string,completedTasks:MonthlyReportTask[],tasks:Task[],users:Array<{id:string;first_name:string;last_name:string}>,selectedStatuses:TaskStatus[]):string {
  const monthDate=new Date(month+'-01T00:00:00')
  const monthTitle=monthDate.toLocaleDateString('ru-RU',{month:'long',year:'numeric'})
  const nextMonthStart=new Date(monthDate.getFullYear(),monthDate.getMonth()+1,1)
  const nextMonthEnd=new Date(monthDate.getFullYear(),monthDate.getMonth()+2,0)
  const nextStart=toLocalDate(nextMonthStart)
  const nextEnd=toLocalDate(nextMonthEnd)
  const completed=completedTasks.filter(task=>selectedStatuses.includes(task.status))
  const planned=tasks.filter(task=>{
    if(!selectedStatuses.includes(task.status)||!['planned','in_progress'].includes(task.status))return false
    const start=task.planned_start_date?.slice(0,10)
    const end=task.planned_due_date?.slice(0,10)
    // Включаем задачи, завершение которых запланировано на следующий месяц.
    return task.status==='in_progress'?(!start||start<=nextEnd):Boolean(end&&end>=nextStart&&end<=nextEnd&&(!start||start<=nextEnd))
  })
  const lines=['Месячный отчёт деятельности команды','За '+monthTitle,'']
  const groups=[
    {title:'Сделано',items:completed},
    {title:'В планах',items:planned},
  ]
  for(const user of users){
    lines.push('## '+user.last_name+' '+user.first_name,'')
    const assignedCompleted=completed.filter(task=>task.assignee_ids.includes(user.id))
    const assignedPlanned=planned.filter(task=>task.assignee_ids.includes(user.id))
    for(const [index,group] of groups.entries()){
      const selected=index===0?assignedCompleted:assignedPlanned
      lines.push('### '+group.title)
      if(selected.length===0)lines.push('- Нет задач')
      for(const task of selected){
        lines.push('- '+task.title+(task.status==='testing'?' (работа выполнена, ожидается проверка и обратная связь)':''))
        if(task.description.trim())lines.push('  '+task.description.trim().replace(/\\n/g,'\n').replace(/\r\n?/g,'\n').replace(/\n/g,'\n  '))
      }
      lines.push('')
    }
  }
  const unassigned=[completed.filter(task=>task.assignee_ids.length===0),planned.filter(task=>task.assignee_ids.length===0)]
  if(unassigned.some(group=>group.length)){
    lines.push('## Без исполнителя','')
    for(let index=0;index<groups.length;index++){
      lines.push('### '+groups[index].title)
      if(unassigned[index].length===0)lines.push('- Нет задач')
      for(const task of unassigned[index]){lines.push('- '+task.title+(task.status==='testing'?' (работа выполнена, ожидается проверка и обратная связь)':''));if(task.description.trim())lines.push('  '+task.description.trim().replace(/\\n/g,'\n').replace(/\r\n?/g,'\n').replace(/\n/g,'\n  '))}
      lines.push('')
    }
  }
  return lines.join('\n').trim()
}
type PrintTask={title:string;description:string}
type PrintGroup={title:string;tasks:PrintTask[]}
type PrintParticipant={name:string;groups:PrintGroup[]}
function DirectorReportPrintBody({content}:{content:string}){
  const lines=content.replace(/\r\n?/g,'\n').split('\n').slice(2)
  const participants:PrintParticipant[]=[]
  let participant:PrintParticipant|undefined
  let group:PrintGroup|undefined
  let task:PrintTask|undefined
  for(const rawLine of lines){
    const line=rawLine.trimEnd()
    if(line.startsWith('## ')){
      participant={name:line.slice(3).trim(),groups:[]}
      participants.push(participant);group=undefined;task=undefined
    }else if(line.startsWith('### ')){
      if(!participant){participant={name:'Без исполнителя',groups:[]};participants.push(participant)}
      group={title:line.slice(4).trim(),tasks:[]};participant.groups.push(group);task=undefined
    }else if(/^\s*-\s+/.test(line)){
      if(!participant){participant={name:'Без исполнителя',groups:[]};participants.push(participant)}
      if(!group){group={title:'Задачи',tasks:[]};participant.groups.push(group)}
      task={title:line.replace(/^\s*-\s+/,'').trim(),description:''};group.tasks.push(task)
    }else if(task&&line.trim()){
      task.description+=(task.description?'\n':'')+line.trim()
    }
  }
  return <div className="director-report-print-content">{participants.map((person,index)=><section className="director-report-print-person" key={person.name+'-'+index}><h2>{person.name}</h2>{person.groups.map((section,groupIndex)=><div className="director-report-print-group" key={section.title+'-'+groupIndex}><h3>{section.title}</h3><ul>{section.tasks.map((item,itemIndex)=><li key={item.title+'-'+itemIndex}><strong className="director-report-print-task-title">{item.title}</strong>{item.description&&<div className="director-report-print-task-description">{item.description.split('\n').map((paragraph,pIndex)=><p key={pIndex}>{paragraph}</p>)}</div>}</li>)}</ul></div>)}</section>)}</div>
}
export function DirectorReportPanel(){
  const queryClient=useQueryClient()
  const [month,setMonth]=useState(()=>toLocalDate(new Date()).slice(0,7))
  const [content,setContent]=useState('')
  const [savedContent,setSavedContent]=useState('')
  const [manualEdit,setManualEdit]=useState(false)
  const [confirmRegenerate,setConfirmRegenerate]=useState(false)
  const [pendingMonth,setPendingMonth]=useState('')
  const [selectedUserIds,setSelectedUserIds]=useState<string[]|null>(null)
  const [selectedStatuses,setSelectedStatuses]=useState<TaskStatus[]>(REPORT_STATUSES)
  const params=useMemo(()=>new URLSearchParams({include_archived:'false'}),[])
  const tasks=useQuery({queryKey:['director-report-tasks'],queryFn:()=>fetchAllTasks(params)})
  const completedTasks=useQuery({queryKey:['director-report-completed-tasks',month],queryFn:()=>api.monthlyReportTasks(month)})
  const directory=useQuery({queryKey:['directory'],queryFn:api.directory})
  const report=useQuery({queryKey:['director-report',month],queryFn:()=>api.directorReport(month),refetchOnWindowFocus:false})
  useEffect(()=>{if(report.data?.month===month){setContent(report.data.content);setSavedContent(report.data.content);setManualEdit(Boolean(report.data.content))}},[month,report.data?.month,report.data?.content])
  const save=useMutation({mutationFn:()=>api.saveDirectorReport(month,content),onSuccess:result=>{setContent(result.content);setSavedContent(result.content);queryClient.invalidateQueries({queryKey:['director-report',month]});window.dispatchEvent(new CustomEvent('defitracker:toast',{detail:{kind:'success',message:'Месячный отчёт сохранён.'}}))}})
  function toggleUser(id:string,checked:boolean){
    const all=directory.data?.items.map(user=>user.id)??[]
    if(manualEdit)setConfirmRegenerate(true)
    setSelectedUserIds(current=>{
      const selected=new Set(current??all)
      if(checked)selected.add(id);else selected.delete(id)
      return Array.from(selected)
    })
  }
  function toggleStatus(status:TaskStatus,checked:boolean){
    if(manualEdit)setConfirmRegenerate(true)
    setSelectedStatuses(current=>checked?[...new Set([...current,status])]:current.filter(item=>item!==status))
  }
  useEffect(()=>{
    if(!tasks.data||!directory.data||!completedTasks.data||report.isFetching||manualEdit)return
    const users=directory.data.items.filter(user=>selectedUserIds===null||selectedUserIds.includes(user.id))
    setContent(buildDirectorReport(month,completedTasks.data.items,tasks.data,users,selectedStatuses))
  },[month,tasks.data,directory.data,completedTasks.data,selectedUserIds,selectedStatuses,manualEdit,report.isFetching])
  const loading=tasks.isFetching||completedTasks.isFetching||directory.isFetching||report.isFetching
  const allUsers=directory.data?.items??[]
  const allUsersSelected=selectedUserIds===null||selectedUserIds.length===allUsers.length
  const reportCharacterCount=Array.from(content).length
  return <section className="panel director-report-panel">
    <div className="panel-heading"><div><h2>Месячный отчёт деятельности команды</h2><p className="muted">Отразите фактически выполненные задачи за выбранный месяц и планы на следующий. Сформированный текст можно свободно изменить или полностью удалить; поддерживается Markdown.</p></div><label className="director-report-month">Месяц<MonthPicker value={month} onChange={nextMonth=>{if(content!==savedContent){setPendingMonth(nextMonth);return}setMonth(nextMonth)}}/></label></div>
    <div className="director-report-filters">
      <fieldset><legend>Участники</legend><label><input type="checkbox" checked={allUsersSelected} onChange={event=>{if(manualEdit)setConfirmRegenerate(true);setSelectedUserIds(event.target.checked?null:[])}}/> Вся команда</label><div className="director-report-filter-list">{allUsers.map(user=><label key={user.id}><input type="checkbox" checked={selectedUserIds===null||selectedUserIds.includes(user.id)} onChange={event=>toggleUser(user.id,event.target.checked)}/>{user.last_name} {user.first_name}</label>)}</div></fieldset>
      <fieldset><legend>Статусы задач</legend><div className="director-report-filter-list">{REPORT_STATUSES.map(status=><label key={status}><input type="checkbox" checked={selectedStatuses.includes(status)} onChange={event=>toggleStatus(status,event.target.checked)}/>{REPORT_STATUS_TITLES[status]}</label>)}</div></fieldset>
    </div>
    <div className="director-report-actions"><button type="button" className="button secondary" disabled={loading} onClick={()=>manualEdit?setConfirmRegenerate(true):setManualEdit(false)}>Сформировать заново</button><button type="button" className="button secondary" onClick={()=>window.print()} disabled={loading||report.isError}><Printer size={14}/>Печать</button><button type="button" className="button primary" onClick={()=>save.mutate()} disabled={save.isPending||report.isFetching||report.isError||report.data?.month!==month||reportCharacterCount>MAX_REPORT_CHARACTERS}><Save size={14}/> {save.isPending?'Сохраняем…':'Сохранить отчёт'}</button></div>
    {loading&&<p className="muted">Загружаем задачи и сохранённый отчёт…</p>}
    {(tasks.error||completedTasks.error||directory.error||report.error)&&<p className="form-error">Не удалось загрузить данные отчёта. Обновите страницу и повторите попытку.</p>}
    {save.error&&<p className="form-error">Не удалось сохранить отчёт.</p>}
    {report.data?.updated_at&&<p className="director-report-saved">Последнее сохранение: {new Date(report.data.updated_at).toLocaleString('ru-RU')}</p>}
    {pendingMonth&&<div className="reason-panel" role="alert"><b>Переключить месяц?</b><p>Несохранённые изменения будут потеряны.</p><div className="director-report-actions"><button type="button" className="button secondary" onClick={()=>setPendingMonth('')}>Отмена</button><button type="button" className="button primary" onClick={()=>{setMonth(pendingMonth);setPendingMonth('')}}>Переключить</button></div></div>}
    {confirmRegenerate&&<div className="reason-panel" role="alert"><b>Переформировать отчёт?</b><p>Ручные изменения текста будут заменены выбранными задачами.</p><div className="director-report-actions"><button className="button secondary" onClick={()=>setConfirmRegenerate(false)}>Отмена</button><button className="button primary" onClick={()=>{setConfirmRegenerate(false);setManualEdit(false)}}>Сформировать</button></div></div>}
    <div className="director-report-editor"><NotesRichEditor className="director-report-rich-editor" value={content} onChange={value=>{setContent(value);setManualEdit(true)}}/></div>
    <p className={reportCharacterCount>MAX_REPORT_CHARACTERS?'director-report-character-count is-over-limit':'director-report-character-count'}>{reportCharacterCount.toLocaleString('ru-RU')} / {MAX_REPORT_CHARACTERS.toLocaleString('ru-RU')} символов</p>
    <p className={content===savedContent?'director-report-saved':'director-report-dirty'}>{content===savedContent?'Все изменения сохранены':'Есть несохранённые изменения'}</p>
    {createPortal(<div className="director-report-print director-report-browser-print"><h1>Месячный отчёт деятельности команды</h1><p className="director-report-print-period">За {new Date(month+'-01T00:00:00').toLocaleDateString('ru-RU',{month:'long',year:'numeric'})}</p><DirectorReportPrintBody content={content}/></div>,document.body)}
  </section>
}
