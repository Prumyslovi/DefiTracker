import {AnimatedPresence} from '../../shared/ui/AnimatedPresence'
import {useMemo,useState} from 'react'
import {useNavigate} from 'react-router-dom'
import {NoteBody} from './NotesWindowHost'
import {useMutation,useQuery,useQueryClient} from '@tanstack/react-query'
import {Pin,Plus,StickyNote,Trash2,Paperclip} from 'lucide-react'
import {api} from '../../api'
import type {Note} from '../../types'

function openNote(note?:Note){window.dispatchEvent(new CustomEvent(note?'defitracker:open-note':'defitracker:new-note',{detail:note?{note}:{}}))}

export function NotesPage(){
 const [deleteTarget,setDeleteTarget]=useState<Note|null>(null);const navigate=useNavigate();const openObject=(kind:string,id:string)=>{if(kind==='task'){window.dispatchEvent(new CustomEvent('defitracker:open-task',{detail:{id}}));return}if(kind==='person'){window.dispatchEvent(new CustomEvent('defitracker:open-person',{detail:{id}}));return}if(kind==='note'){window.dispatchEvent(new CustomEvent('defitracker:open-note',{detail:{id}}));return}navigate('/helpdesk?request='+encodeURIComponent(id))}
 const qc=useQueryClient();const query=useQuery({queryKey:['notes'],queryFn:api.notes});const items=useMemo(()=>query.data?.items??[],[query.data])
 const pin=useMutation({mutationFn:(note:Note)=>api.saveNote(note.id,{title:note.title,content:note.content,color:note.color,is_pinned:!note.is_pinned}),onSuccess:()=>qc.invalidateQueries({queryKey:['notes']})})
 const updatedCheck=(content:string,line:number,checked:boolean)=>{const lines=content.split('\n');lines[line]=lines[line].replace(/^(\s*[-*]\s+\[)[ xX](\])/,'$1'+(checked?'x':' ')+'$2');return lines.join('\n')}
 const toggle=useMutation({
  mutationFn:({note,line,checked}:{note:Note;line:number;checked:boolean})=>api.saveNote(note.id,{title:note.title,content:updatedCheck(note.content,line,checked),color:note.color,is_pinned:note.is_pinned}),
  onError:(_error,{note,line,checked})=>qc.setQueryData(['notes'],(old:{items:Note[]}|undefined)=>old?{...old,items:old.items.map(n=>n.id===note.id&&n.content===updatedCheck(note.content,line,checked)?{...n,content:note.content}:n)}:old),
  onSettled:()=>qc.invalidateQueries({queryKey:['notes']})
 })
 function toggleFromCard(note:Note,line:number,checked:boolean){
  const detail={id:note.id,line,checked,base:note.content,handled:false,conflict:false}
  window.dispatchEvent(new CustomEvent('defitracker:toggle-note-check',{detail}))
  if(detail.conflict){window.dispatchEvent(new CustomEvent('defitracker:toast',{detail:{kind:'error',message:'Сначала дождитесь сохранения открытой заметки.'}}));return}
  if(!detail.handled){qc.setQueryData(['notes'],(old:{items:Note[]}|undefined)=>old?{...old,items:old.items.map(n=>n.id===note.id?{...n,content:updatedCheck(n.content,line,checked)}:n)}:old);toggle.mutate({note,line,checked})}
 }
 const remove=useMutation({mutationFn:(id:string)=>api.deleteNote(id),onSuccess:()=>{setDeleteTarget(null);qc.invalidateQueries({queryKey:['notes']})}})
 return <div className="page-stack notes-page"><header className="page-heading"><div><div className="eyebrow">ЛИЧНОЕ ПРОСТРАНСТВО</div><h1>Заметки</h1><p className="muted">Личные записи, видимые только вам. Открытые заметки остаются поверх системы и не блокируют работу.</p></div><button className="button primary" onClick={()=>openNote()}><Plus size={16}/> Новая заметка</button></header>
 {toggle.isError&&<p className="form-error">Не удалось сохранить отметку. Повторите попытку.</p>}
 {query.isLoading?<div className="empty-state">Загружаем заметки…</div>:query.isError?<div className="empty-state error-state">Не удалось загрузить заметки.</div>:items.length===0?<div className="notes-empty"><StickyNote size={34}/><b>Пока нет заметок</b><span>Создайте первую запись — она будет доступна только вам.</span></div>:<div className="notes-grid">{items.map(note=><article className={'sticky-note sticky-'+note.color} key={note.id}><header><button type="button" className="note-pin" onClick={()=>pin.mutate(note)} title={note.is_pinned?'Открепить':'Закрепить'}><Pin size={14} fill={note.is_pinned?'currentColor':'none'}/></button><button type="button" className="note-card-title" onClick={()=>openNote(note)}>{note.title}</button><button type="button" className="note-delete-icon" title="Удалить заметку" onClick={()=>setDeleteTarget(note)}><Trash2 size={14}/></button></header><div role="button" tabIndex={0} className="sticky-note-body" onClick={()=>openNote(note)} onKeyDown={e=>{if(e.key==="Enter"||e.key===" "){e.preventDefault();openNote(note)}}}><div className="note-card-preview" onClick={event=>{if((event.target as HTMLElement).closest('input,button'))event.stopPropagation()}} onKeyDown={event=>{if((event.target as HTMLElement).closest('input,button'))event.stopPropagation()}}><NoteBody content={note.content} onOpen={openObject} onToggle={toggle.isPending?undefined:(line,checked)=>toggleFromCard(note,line,checked)}/></div><span className="note-updated">{note.attachments?.length? <><Paperclip size={11}/> {note.attachments.length} </>:null}{new Date(note.updated_at).toLocaleDateString('ru-RU')}</span></div></article>)}</div>}
  {<AnimatedPresence active={Boolean(deleteTarget)}>{deleteTarget&&<div className="modal-backdrop note-delete-backdrop" onMouseDown={e=>{if(e.target===e.currentTarget)setDeleteTarget(null)}}><section className="note-delete-dialog" role="dialog" aria-modal="true" aria-labelledby="note-list-delete-title"><h2 id="note-list-delete-title">Удалить заметку?</h2><p>Заметка будет перемещена в архив. Администратор сможет восстановить её вместе с вложениями.</p><div><button type="button" className="button secondary" onClick={()=>setDeleteTarget(null)}>Отмена</button><button type="button" className="button danger-ghost" disabled={remove.isPending} onClick={()=>remove.mutate(deleteTarget.id)}><Trash2 size={14}/> Переместить в архив</button></div>{remove.isError&&<p className="form-error">Не удалось удалить заметку.</p>}</section></div>}</AnimatedPresence>}
 </div>
}
