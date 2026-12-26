import {useEffect,useMemo,useState} from 'react'
import {useMutation,useQuery,useQueryClient} from '@tanstack/react-query'
import {Printer,Save,RefreshCw} from 'lucide-react'
import {api,fetchAllTasks} from '../../api'
import type {Task} from '../../types'
import {NotesRichEditor} from '../notes/NotesRichEditor'
import {NoteBody} from '../notes/NotesWindowHost'
import {toLocalDate} from '../../shared/lib/date'

function buildDirectorReport(month:string,tasks:Task[],users:Array<{id:string;first_name:string;last_name:string}>):string {
  const titleDate=new Date(month+'-01T00:00:00')
  const title=titleDate.toLocaleDateString('ru-RU',{month:'long',year:'numeric'})
  const lines=['Отчёт о выполненных и планируемых задачах','За '+title,'']
  const groups=[
    {title:'Сделано',statuses:['successful']},
    {title:'На тестировании',statuses:['testing']},
    {title:'В планах',statuses:['planned','in_progress']},
  ]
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
  const params=useMemo(()=>new URLSearchParams({type:'standard',include_archived:'true'}),[])
  const tasks=useQuery({queryKey:['director-report-tasks'],queryFn:()=>fetchAllTasks(params)})
  const directory=useQuery({queryKey:['directory'],queryFn:api.directory})
  const report=useQuery({queryKey:['director-report',month],queryFn:()=>api.directorReport(month)})
  useEffect(()=>{if(!report.isLoading&&report.data)setContent(report.data.content)},[month,report.data,report.isLoading])
  const save=useMutation({mutationFn:()=>api.saveDirectorReport(month,content),onSuccess:result=>{setContent(result.content);queryClient.invalidateQueries({queryKey:['director-report',month]})}})
  function generate(){if(!tasks.data||!directory.data)return;setContent(buildDirectorReport(month,tasks.data,directory.data.items))}
  const loading=tasks.isLoading||directory.isLoading||report.isLoading
  return <section className="panel director-report-panel">
    <div className="panel-heading"><div><h2>Ежемесячный отчёт для директора</h2><p className="muted">Состояние задач команды на момент формирования. Сохранённый текст можно изменять без создания версий.</p></div><label className="director-report-month">Месяц<input type="month" value={month} onChange={event=>setMonth(event.target.value)}/></label></div>
    <div className="director-report-actions"><button type="button" className="button secondary" onClick={generate} disabled={loading||tasks.isError||directory.isError}><RefreshCw size={14}/> Сформировать из задач</button><button type="button" className="button primary" onClick={()=>save.mutate()} disabled={!content.trim()||save.isPending}><Save size={14}/> {save.isPending?'Сохраняем…':'Сохранить отчёт'}</button><button type="button" className="button secondary" onClick={()=>window.print()} disabled={!content.trim()}><Printer size={14}/> Печать / PDF</button></div>
    {loading&&<p className="muted">Загружаем задачи и сохранённый отчёт…</p>}
    {(tasks.error||directory.error||report.error)&&<p className="form-error">Не удалось загрузить данные отчёта. Обновите страницу и повторите попытку.</p>}
    {save.error&&<p className="form-error">Не удалось сохранить отчёт.</p>}
    {report.data?.updated_at&&<p className="director-report-saved">Последнее сохранение: {new Date(report.data.updated_at).toLocaleString('ru-RU')}</p>}
    <div className="director-report-editor"><NotesRichEditor value={content} onChange={setContent}/></div>
    <div className="director-report-print"><h1>Отчёт для директора</h1><NoteBody content={content} onOpen={()=>{}}/></div>
  </section>
}
