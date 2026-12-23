import {useMemo,useState} from 'react'
import {useNavigate} from 'react-router-dom'
import {NoteBody} from './NotesWindowHost'
import {useMutation,useQuery,useQueryClient} from '@tanstack/react-query'
import {Pin,Plus,StickyNote,Trash2,Paperclip} from 'lucide-react'
import {api} from '../../api'
import type {Note} from '../../types'

function openNote(note?:Note){window.dispatchEvent(new CustomEvent(note?'defitracker:open-note':'defitracker:new-note',{detail:note?{note}:{}}))}

export function NotesPage(){
 const [deleteTarget,setDeleteTarget]=useState<Note|null>(null);const navigate=useNavigate();const openObject=(kind:string,id:string)=>{if(kind==='task'){window.dispatchEvent(new CustomEvent('defitracker:open-task',{detail:{id}}));return}if(kind==='person'){window.dispatchEvent(new CustomEvent('defitracker:open-person',{detail:{id}}));return}navigate('/helpdesk?request='+encodeURIComponent(id))}
 const qc=useQueryClient();const query=useQuery({queryKey:['notes'],queryFn:api.notes});const items=useMemo(()=>query.data?.items??[],[query.data])
 const pin=useMutation({mutationFn:(note:Note)=>api.saveNote(note.id,{title:note.title,content:note.content,color:note.color,is_pinned:!note.is_pinned}),onSuccess:()=>qc.invalidateQueries({queryKey:['notes']})})
 const remove=useMutation({mutationFn:(id:string)=>api.deleteNote(id),onSuccess:()=>{setDeleteTarget(null);qc.invalidateQueries({queryKey:['notes']})}})
 return <div className="page-stack notes-page"><header className="page-heading"><div><div className="eyebrow">ЛИЧНОЕ ПРОСТРАНСТВО</div><h1>Заметки</h1><p className="muted">Личные записи, видимые только вам. Открытые заметки остаются поверх системы и не блокируют работу.</p></div><button className="button primary" onClick={()=>openNote()}><Plus size={16}/> Новая заметка</button></header>
 {query.isLoading?<div className="empty-state">Загружаем заметки…</div>:query.isError?<div className="empty-state error-state">Не удалось загрузить заметки.</div>:items.length===0?<div className="notes-empty"><StickyNote size={34}/><b>Пока нет заметок</b><span>Создайте первую запись — она будет доступна только вам.</span></div>:<div className="notes-grid">{items.map(note=><article className={'sticky-note sticky-'+note.color} key={note.id}><header><button type="button" className="note-pin" onClick={()=>pin.mutate(note)} title={note.is_pinned?'Открепить':'Закрепить'}><Pin size={14} fill={note.is_pinned?'currentColor':'none'}/></button><button type="button" className="note-card-title" onClick={()=>openNote(note)}>{note.title}</button><button type="button" className="note-delete-icon" title="Удалить навсегда" onClick={()=>setDeleteTarget(note)}><Trash2 size={14}/></button></header><div role="button" tabIndex={0} className="sticky-note-body" onClick={()=>openNote(note)} onKeyDown={e=>{if(e.key==="Enter"||e.key===" "){e.preventDefault();openNote(note)}}}><div className="note-card-preview"><NoteBody content={note.content} onOpen={openObject}/></div><span className="note-updated">{note.attachments?.length? <><Paperclip size={11}/> {note.attachments.length} </>:null}{new Date(note.updated_at).toLocaleDateString('ru-RU')}</span></div></article>)}</div>}
  {deleteTarget&&<div className="modal-backdrop note-delete-backdrop" onMouseDown={e=>{if(e.target===e.currentTarget)setDeleteTarget(null)}}><section className="note-delete-dialog" role="dialog" aria-modal="true" aria-labelledby="note-list-delete-title"><h2 id="note-list-delete-title">Удалить заметку?</h2><p>Заметка и все её вложения будут удалены без возможности восстановления.</p><div><button type="button" className="button secondary" onClick={()=>setDeleteTarget(null)}>Отмена</button><button type="button" className="button danger-ghost" disabled={remove.isPending} onClick={()=>remove.mutate(deleteTarget.id)}><Trash2 size={14}/> Удалить навсегда</button></div>{remove.isError&&<p className="form-error">Не удалось удалить заметку.</p>}</section></div>}
 </div>
}
