import {useEffect,useMemo,useState} from 'react'
import {useMutation,useQuery,useQueryClient} from '@tanstack/react-query'
import {Printer,Save,RefreshCw} from 'lucide-react'
import {api,fetchAllTasks} from '../../api'
import {type Task,type TaskStatus} from '../../types'
import {NotesRichEditor} from '../notes/NotesRichEditor'
import {NoteBody} from '../notes/NotesWindowHost'
import {toLocalDate} from '../../shared/lib/date'

const REPORT_STATUSES:TaskStatus[]=['successful','testing','planned','in_progress']
const REPORT_STATUS_TITLES:Record<TaskStatus,string>={successful:'Выполнено',testing:'Тестирование',planned:'Планирование',in_progress:'В работе',reassessment:'Переоценка',not_relevant:'Неактуально'}

function buildDirectorReport(month:string,tasks:Task[],users:Array<{id:string;first_name:string;last_name:string}>,selectedStatuses:TaskStatus[]):string {
  const titleDate=new Date(month+'-01T00:00:00')
  const title=titleDate.toLocaleDateString('ru-RU',{month:'long',year:'numeric'})
  const lines=['Отчёт о выполненных и планируемых задачах','За '+title,'']
  const groups=[
    {title:'Сделано',statuses:['successful'] as TaskStatus[]},
    {title:'На тестировании',statuses:['testing'] as TaskStatus[]},
    {title:'В планах',statuses:['planned','in_progress'] as TaskStatus[]},
  ].map(group=>({...group,statuses:group.statuses.filter(status=>selectedStatuses.includes(status))})).filter(group=>group.statuses.length>0)
  for(const user of users){
    lines.push('## '+user.last_name+' '+user.first_name,'')
    const assigned=tasks.filter(task=>task.assignee_ids.includes(user.id))
    for(const group of groups){
      const selected=assigned.filter(task=>group.statuses.includes(task.status))
      lines.push('### '+group.title)
      if(selected.length===0) lines.push('- Нет задач')
      for(const task of selected){
        lines.push('- **'+task.title+'**')
        if(task.description.trim()) lines.push('  '+task.description.trim().replace(/\n/g,'\n  '))
      }
      lines.push('')
    }
  }
  const unassigned=tasks.filter(task=>task.assignee_ids.length===0&&groups.some(group=>group.statuses.includes(task.status)))
  if(unassigned.length){
    lines.push('## Без исполнителя','')
    for(const group of groups){
      const selected=unassigned.filter(task=>group.statuses.includes(task.status))
      lines.push('### '+group.title)
      if(selected.length===0)lines.push('- Нет задач')
      for(const task of selected){lines.push('- **'+task.title+'**');if(task.description.trim())lines.push('  '+task.description.trim().replace(/\n/g,'\n  '))}
      lines.push('')
    }
  }
  return lines.join('\n').trim()
}

export function DirectorReportPanel(){
  const queryClient=useQueryClient()
  const [month,setMonth]=useState(()=>toLocalDate(new Date()).slice(0,7))
  const [content,setContent]=useState('')
  const [selectedUserIds,setSelectedUserIds]=useState<string[]|null>(null)
  const [selectedStatuses,setSelectedStatuses]=useState<TaskStatus[]>(REPORT_STATUSES)
  const params=useMemo(()=>new URLSearchParams({type:'standard',include_archived:'true'}),[])
  const tasks=useQuery({queryKey:['director-report-tasks'],queryFn:()=>fetchAllTasks(params)})
  const directory=useQuery({queryKey:['directory'],queryFn:api.directory})
  const report=useQuery({queryKey:['director-report',month],queryFn:()=>api.directorReport(month)})
  useEffect(()=>{setContent('')},[month])
  useEffect(()=>{if(report.data?.month===month)setContent(report.data.content)},[month,report.data?.month])
  const save=useMutation({mutationFn:()=>api.saveDirectorReport(month,content),onSuccess:result=>{setContent(result.content);queryClient.invalidateQueries({queryKey:['director-report',month]})}})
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
  async function generate(){
    const [taskResult,directoryResult]=await Promise.all([tasks.refetch(),directory.refetch()])
    if(taskResult.isError||directoryResult.isError||!taskResult.data||!directoryResult.data)return
    const users=directoryResult.data.items.filter(user=>selectedUserIds===null||selectedUserIds.includes(user.id))
    setContent(buildDirectorReport(month,taskResult.data,users,selectedStatuses))
  }
  const loading=tasks.isFetching||directory.isFetching||report.isFetching
  const allUsers=directory.data?.items??[]
  const allUsersSelected=selectedUserIds===null||selectedUserIds.length===allUsers.length
  return <section className="panel director-report-panel">
    <div className="panel-heading"><div><h2>Ежемесячный отчёт для директора</h2><p className="muted">Выберите сотрудников и статусы, сформируйте черновик, затем свободно отредактируйте его. Сохраняется один текст на месяц без версий.</p></div><label className="director-report-month">Месяц<input type="month" value={month} onChange={event=>setMonth(event.target.value)}/></label></div>
    <div className="director-report-filters">
      <fieldset><legend>Участники</legend><label><input type="checkbox" checked={allUsersSelected} onChange={event=>setSelectedUserIds(event.target.checked?null:[])}/> Вся команда</label><div className="director-report-filter-list">{allUsers.map(user=><label key={user.id}><input type="checkbox" checked={selectedUserIds===null||selectedUserIds.includes(user.id)} onChange={event=>toggleUser(user.id,event.target.checked)}/>{user.last_name} {user.first_name}</label>)}</div></fieldset>
      <fieldset><legend>Статусы задач</legend><div className="director-report-filter-list">{REPORT_STATUSES.map(status=><label key={status}><input type="checkbox" checked={selectedStatuses.includes(status)} onChange={event=>toggleStatus(status,event.target.checked)}/>{REPORT_STATUS_TITLES[status]}</label>)}</div></fieldset>
    </div>
    <div className="director-report-actions"><button type="button" className="button secondary" onClick={generate} disabled={loading||tasks.isFetching||directory.isFetching||tasks.isError||directory.isError||selectedStatuses.length===0}><RefreshCw size={14}/> Сформировать из задач</button><button type="button" className="button primary" onClick={()=>save.mutate()} disabled={!content.trim()||save.isPending||report.isFetching}><Save size={14}/> {save.isPending?'Сохраняем…':'Сохранить отчёт'}</button><button type="button" className="button secondary" onClick={()=>window.print()} disabled={!content.trim()}><Printer size={14}/> Печать / PDF</button></div>
    {loading&&<p className="muted">Загружаем задачи и сохранённый отчёт…</p>}
    {(tasks.error||directory.error||report.error)&&<p className="form-error">Не удалось загрузить данные отчёта. Обновите страницу и повторите попытку.</p>}
    {save.error&&<p className="form-error">Не удалось сохранить отчёт.</p>}
    {report.data?.updated_at&&<p className="director-report-saved">Последнее сохранение: {new Date(report.data.updated_at).toLocaleString('ru-RU')}</p>}
    <div className="director-report-editor"><NotesRichEditor value={content} onChange={setContent}/></div>
    <div className="director-report-print"><h1>Отчёт для директора</h1><NoteBody content={content} onOpen={()=>{}}/></div>
  </section>
}
