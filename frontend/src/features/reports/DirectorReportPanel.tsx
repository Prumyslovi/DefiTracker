import {useEffect,useMemo,useRef,useState} from 'react'
import html2canvas from 'html2canvas'
import {jsPDF} from 'jspdf'
import {useMutation,useQuery,useQueryClient} from '@tanstack/react-query'
import {Download,Printer,Save} from 'lucide-react'
import {api,fetchAllTasks} from '../../api'
import {type MonthlyReportTask,type Task,type TaskStatus} from '../../types'
import {NotesRichEditor} from '../notes/NotesRichEditor'
import {NoteBody} from '../notes/NotesWindowHost'
import {toLocalDate} from '../../shared/lib/date'

const MAX_REPORT_CHARACTERS=100000
const REPORT_STATUSES:TaskStatus[]=['successful','testing','planned','in_progress']
const REPORT_STATUS_TITLES:Record<TaskStatus,string>={successful:'Выполнено',testing:'Выполнено — ожидает результатов и обратной связи',planned:'Планирование',in_progress:'В работе',reassessment:'Переоценка',not_relevant:'Неактуально'}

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
    const start=task.planned_start_date||task.planned_due_date
    const end=task.planned_due_date||task.planned_start_date
    return Boolean(start&&end&&start<=nextEnd&&end>=nextStart)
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
        if(task.description.trim())lines.push('  '+task.description.trim().replace(/\n/g,'\n  '))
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
      for(const task of unassigned[index]){lines.push('- '+task.title+(task.status==='testing'?' (работа выполнена, ожидается проверка и обратная связь)':''));if(task.description.trim())lines.push('  '+task.description.trim().replace(/\n/g,'\n  '))}
      lines.push('')
    }
  }
  return lines.join('\n').trim()
}
export function DirectorReportPanel({onPrint}:{onPrint?:()=>void}={}){
  const queryClient=useQueryClient()
  const printContentRef=useRef<HTMLDivElement>(null)
  const [month,setMonth]=useState(()=>toLocalDate(new Date()).slice(0,7))
  const [content,setContent]=useState('')
  const [savedContent,setSavedContent]=useState('')
  const [selectedUserIds,setSelectedUserIds]=useState<string[]|null>(null)
  const [selectedStatuses,setSelectedStatuses]=useState<TaskStatus[]>(REPORT_STATUSES)
  const params=useMemo(()=>new URLSearchParams({include_archived:'false'}),[])
  const tasks=useQuery({queryKey:['director-report-tasks'],queryFn:()=>fetchAllTasks(params)})
  const completedTasks=useQuery({queryKey:['director-report-completed-tasks',month],queryFn:()=>api.monthlyReportTasks(month)})
  const directory=useQuery({queryKey:['directory'],queryFn:api.directory})
  const report=useQuery({queryKey:['director-report',month],queryFn:()=>api.directorReport(month)})
  useEffect(()=>{if(report.data?.month===month){setContent(report.data.content);setSavedContent(report.data.content)}},[month,report.data?.month,report.data?.content])
  async function downloadPdf(){
    const node=printContentRef.current
    if(!node)throw new Error('Не удалось подготовить документ для PDF.')
    const canvas=await html2canvas(node,{scale:2,backgroundColor:getComputedStyle(document.documentElement).getPropertyValue('--surface').trim()||'#fff',useCORS:true,logging:false})
    const pdf=new jsPDF({orientation:'portrait',unit:'mm',format:'a4',compress:true})
    const pageWidth=210,pageHeight=297,margin=12
    const imageWidth=pageWidth-margin*2
    const imageHeight=canvas.height*imageWidth/canvas.width
    const pageContentHeight=pageHeight-margin*2
    const pageCount=Math.max(1,Math.ceil(imageHeight/pageContentHeight))
    const image=canvas.toDataURL('image/jpeg',0.94)
    for(let page=0;page<pageCount;page++){
      if(page>0)pdf.addPage()
      pdf.addImage(image,'JPEG',margin,margin-page*pageContentHeight,imageWidth,imageHeight,undefined,'FAST')
    }
    pdf.save('Отчёт-команды-'+month+'.pdf')
  }
  const save=useMutation({mutationFn:()=>api.saveDirectorReport(month,content),onSuccess:async result=>{setContent(result.content);setSavedContent(result.content);queryClient.invalidateQueries({queryKey:['director-report',month]});try{await downloadPdf()}catch{window.dispatchEvent(new CustomEvent('defitracker:toast',{detail:{message:'Отчёт сохранён, но PDF сформировать не удалось.'}}))}}})
  function toggleUser(id:string,checked:boolean){
    const all=directory.data?.items.map(user=>user.id)??[]
    setSelectedUserIds(current=>{
      const selected=new Set(current??all)
      if(checked)selected.add(id);else selected.delete(id)
      return Array.from(selected)
    })
  }
  function toggleStatus(status:TaskStatus,checked:boolean){
    setSelectedStatuses(current=>checked?[...new Set([...current,status])]:current.filter(item=>item!==status))
  }
  useEffect(()=>{
    if(!tasks.data||!directory.data||!completedTasks.data||selectedStatuses.length===0)return
    const users=directory.data.items.filter(user=>selectedUserIds===null||selectedUserIds.includes(user.id))
    setContent(buildDirectorReport(month,completedTasks.data.items,tasks.data,users,selectedStatuses))
  },[month,tasks.data,directory.data,completedTasks.data,selectedUserIds,selectedStatuses])
  const loading=tasks.isFetching||completedTasks.isFetching||directory.isFetching||report.isFetching
  const allUsers=directory.data?.items??[]
  const allUsersSelected=selectedUserIds===null||selectedUserIds.length===allUsers.length
  const reportCharacterCount=Array.from(content).length
  return <section className="panel director-report-panel">
    <div className="panel-heading"><div><h2>Месячный отчёт деятельности команды</h2><p className="muted">Отразите фактически выполненные задачи за выбранный месяц и планы на следующий. Сформированный текст можно свободно изменить или полностью удалить; поддерживается Markdown.</p></div><label className="director-report-month">Месяц<input type="month" value={month} onChange={event=>{const nextMonth=event.target.value;if(content!==savedContent&&!window.confirm('Есть несохранённые изменения. Переключить месяц и потерять их?'))return;setMonth(nextMonth)}}/></label></div>
    <div className="director-report-filters">
      <fieldset><legend>Участники</legend><label><input type="checkbox" checked={allUsersSelected} onChange={event=>setSelectedUserIds(event.target.checked?null:[])}/> Вся команда</label><div className="director-report-filter-list">{allUsers.map(user=><label key={user.id}><input type="checkbox" checked={selectedUserIds===null||selectedUserIds.includes(user.id)} onChange={event=>toggleUser(user.id,event.target.checked)}/>{user.last_name} {user.first_name}</label>)}</div></fieldset>
      <fieldset><legend>Статусы задач</legend><div className="director-report-filter-list">{REPORT_STATUSES.map(status=><label key={status}><input type="checkbox" checked={selectedStatuses.includes(status)} onChange={event=>toggleStatus(status,event.target.checked)}/>{REPORT_STATUS_TITLES[status]}</label>)}</div></fieldset>
    </div>
    <div className="director-report-actions"><button type="button" className="button secondary" onClick={()=>onPrint?onPrint():window.print()} disabled={loading||report.isError}><Printer size={14}/>Печать</button><button type="button" className="button secondary" onClick={()=>void downloadPdf().catch(()=>window.dispatchEvent(new CustomEvent('defitracker:toast',{detail:{message:'Не удалось сформировать PDF отчёта.'}})))} disabled={loading||report.isError}><Download size={14}/>Скачать PDF</button><button type="button" className="button primary" onClick={()=>save.mutate()} disabled={save.isPending||report.isFetching||report.isError||report.data?.month!==month||reportCharacterCount>MAX_REPORT_CHARACTERS}><Save size={14}/> {save.isPending?'Сохраняем…':'Сохранить отчёт'}</button></div>
    {loading&&<p className="muted">Загружаем задачи и сохранённый отчёт…</p>}
    {(tasks.error||completedTasks.error||directory.error||report.error)&&<p className="form-error">Не удалось загрузить данные отчёта. Обновите страницу и повторите попытку.</p>}
    {save.error&&<p className="form-error">Не удалось сохранить отчёт.</p>}
    {report.data?.updated_at&&<p className="director-report-saved">Последнее сохранение: {new Date(report.data.updated_at).toLocaleString('ru-RU')}</p>}
    <div className="director-report-editor"><NotesRichEditor value={content} onChange={setContent}/></div>
    <p className={reportCharacterCount>MAX_REPORT_CHARACTERS?'director-report-character-count is-over-limit':'director-report-character-count'}>{reportCharacterCount.toLocaleString('ru-RU')} / {MAX_REPORT_CHARACTERS.toLocaleString('ru-RU')} символов</p>
    <p className={content===savedContent?'director-report-saved':'director-report-dirty'}>{content===savedContent?'Все изменения сохранены':'Есть несохранённые изменения'}</p>
    <div className="director-report-print director-report-pdf-source" ref={printContentRef}><h1>Месячный отчёт деятельности команды</h1><p>За {new Date(month+'-01T00:00:00').toLocaleDateString('ru-RU',{month:'long',year:'numeric'})}</p><NoteBody content={content} onOpen={()=>{}}/></div>
    <div className="director-report-print director-report-browser-print"><h1>Месячный отчёт деятельности команды</h1><p>За {new Date(month+'-01T00:00:00').toLocaleDateString('ru-RU',{month:'long',year:'numeric'})}</p><NoteBody content={content} onOpen={()=>{}}/></div>
  </section>
}
