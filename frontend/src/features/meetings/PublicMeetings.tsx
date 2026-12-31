import {useState} from 'react'
import {useMutation,useQuery,useQueryClient} from '@tanstack/react-query'
import {CalendarClock,Plus} from 'lucide-react'
import {api} from '../../api'
import type {PublicMeeting} from '../../types'
import {DateTimePicker} from '../../shared/ui/DateTimePicker'
import {NotesRichEditor} from '../notes/NotesRichEditor'
import {NoteBody} from '../notes/NotesWindowHost'
import {MeetingLocation} from './MeetingLocation'
import {MeetingParticipants,responseLabels,type ParticipantType} from './MeetingParticipants'
import {MeetingCreateDialog,localDateTime} from './MeetingCreateDialog'

export function PublicMeetings({token,submitterId}:{token:string;submitterId:string}){
 const qc=useQueryClient()
 const [showCreate,setShowCreate]=useState(false)
 const meetings=useQuery({queryKey:['public-helpdesk-meetings',token],queryFn:()=>api.publicHelpdeskMeetings(token),refetchInterval:30000})
 const directory=useQuery({queryKey:['public-meeting-directory',token],queryFn:()=>api.publicMeetingDirectory(token),enabled:showCreate})
 const refresh=()=>{qc.invalidateQueries({queryKey:['public-helpdesk-meetings',token]});qc.invalidateQueries({queryKey:['public-helpdesk-notifications',token]})}
 return <details className="public-helpdesk-card public-collapsible-section">
  <summary><CalendarClock size={17}/> Встречи</summary>
  <section className="public-meetings">
   <button type="button" className="button primary" onClick={()=>setShowCreate(true)}><Plus size={16}/> Создать встречу</button>
   {showCreate&&directory.isLoading&&<p className="muted">Загружаем справочник…</p>}
   {showCreate&&directory.error&&<p className="form-error">Не удалось загрузить список сотрудников. <button type="button" className="text-button" onClick={()=>directory.refetch()}>Повторить</button></p>}
   {showCreate&&directory.data&&<MeetingCreateDialog internalOptions={directory.data.internal} submitterOptions={directory.data.submitters} submitterSelf={submitterId} onCreate={input=>api.createPublicMeeting(token,input)} onClose={()=>setShowCreate(false)} onCreated={()=>{setShowCreate(false);refresh()}}/>}
   {meetings.isLoading?<p className="muted">Загружаем встречи…</p>:meetings.error?<p className="form-error">{meetings.error.message}</p>:!(meetings.data?.items.length)?<p className="muted">Встреч пока нет.</p>:meetings.data.items.map(meeting=><PublicMeetingCard key={meeting.id} token={token} meeting={meeting} onChanged={refresh}/>)}
  </section>
 </details>
}
function PublicMeetingCard({token,meeting,onChanged}:{token:string;meeting:PublicMeeting;onChanged:()=>void}){
 const [editTime,setEditTime]=useState(false),[start,setStart]=useState(''),[end,setEnd]=useState(''),[comment,setComment]=useState('')
 const [editOutcome,setEditOutcome]=useState(false),[outcome,setOutcome]=useState('')
 const [open,setOpen]=useState(false)
 const started=Date.parse(meeting.starts_at)<=Date.now(),finished=Date.parse(meeting.ends_at)<=Date.now()
 const upcoming=!started&&meeting.status==='scheduled'
 const organizer=meeting.is_organizer
 const action=useMutation({mutationFn:(operation:()=>Promise<unknown>)=>operation(),onSettled:()=>onChanged()})
 function beginTime(){setStart(localDateTime(new Date(meeting.starts_at)));setEnd(localDateTime(new Date(meeting.ends_at)));setEditTime(true);setOpen(true)}
 function attendance(type:ParticipantType,id:string,attended:boolean){action.mutate(()=>api.savePublicMeetingAttendance(token,meeting.id,{participant_type:type,participant_id:id,attended}))}
 const validTime=Boolean(start&&end&&Date.parse(start)>Date.now()&&Date.parse(end)>Date.parse(start)&&Date.parse(end)-Date.parse(start)<=86400000)
 return <article className="public-meeting-invitation">
  <div><b>{meeting.title}</b><span>{new Date(meeting.starts_at).toLocaleString('ru-RU',{dateStyle:'medium',timeStyle:'short'})} — {new Date(meeting.ends_at).toLocaleString('ru-RU',{dateStyle:'short',timeStyle:'short'})}</span></div>
  <small className={'meeting-response response-'+meeting.my_response}>{organizer?'Вы организатор':responseLabels[meeting.my_response]}</small>
  <MeetingLocation meeting={meeting}/>
  {meeting.purpose&&<p>{meeting.purpose}</p>}{meeting.description&&<p>{meeting.description}</p>}
  {upcoming&&<div className="meeting-response-actions">{organizer?<button type="button" className="button secondary small" onClick={beginTime}>Изменить время</button>:<>
   <button type="button" className="button primary small" disabled={action.isPending} onClick={()=>action.mutate(()=>api.respondPublicMeeting(token,meeting.id,{response:'attending'}))}>Буду</button>
   <button type="button" className="button secondary small" disabled={action.isPending} onClick={()=>action.mutate(()=>api.respondPublicMeeting(token,meeting.id,{response:'not_attending'}))}>Не буду</button>
   <button type="button" className="button secondary small" onClick={beginTime}>Предложить перенос</button></>}</div>}
  {upcoming&&editTime&&<div className="meeting-proposal-form"><label>Начало<DateTimePicker value={start} onChange={setStart}/></label><label>Окончание<DateTimePicker value={end} min={start} onChange={setEnd}/></label>{!organizer&&<label>Комментарий<input value={comment} maxLength={2000} onChange={e=>setComment(e.target.value)}/></label>}<div><button type="button" className="button secondary" onClick={()=>setEditTime(false)}>Отмена</button><button type="button" className="button primary" disabled={!validTime||action.isPending} onClick={()=>action.mutate(async()=>{const times={starts_at:new Date(start).toISOString(),ends_at:new Date(end).toISOString()};if(organizer)await api.reschedulePublicMeeting(token,meeting.id,times);else await api.respondPublicMeeting(token,meeting.id,{response:'time_proposed',proposed_start_at:times.starts_at,proposed_end_at:times.ends_at,comment});setEditTime(false)})}>{organizer?'Перенести встречу':'Отправить предложение'}</button></div></div>}
  <button type="button" className="button secondary small" aria-expanded={open} onClick={()=>setOpen(!open)}>{open?'Скрыть участников':'Участники и подробности'}</button>
  {open&&<MeetingParticipants meeting={meeting} visible started={started} busy={action.isPending} onApprove={organizer&&upcoming?(kind,id)=>action.mutate(()=>api.acceptPublicMeetingProposal(token,meeting.id,kind,id)):undefined} onAttendance={organizer&&started&&meeting.status!=='cancelled'?attendance:undefined} onAll={organizer&&started&&meeting.status!=='cancelled'?()=>action.mutate(()=>Promise.all([...meeting.internal_participants.map(p=>api.savePublicMeetingAttendance(token,meeting.id,{participant_type:'internal',participant_id:p.user_id,attended:true})),...meeting.submitter_participants.map(p=>api.savePublicMeetingAttendance(token,meeting.id,{participant_type:'submitter',participant_id:p.submitter_id,attended:true})),...meeting.external_participants.map(p=>api.savePublicMeetingAttendance(token,meeting.id,{participant_type:'external',participant_id:p.id,attended:true}))])):undefined}/>}
  {finished&&meeting.status!=='cancelled'&&<div className="public-meeting-outcome"><b>Итог встречи</b>{meeting.outcome&&<NoteBody content={meeting.outcome} onOpen={()=>{}}/>}{organizer&&<button type="button" className="button secondary small" onClick={()=>{setOutcome(meeting.outcome);setEditOutcome(!editOutcome)}}>{editOutcome?'Отмена':'Заполнить итог'}</button>}{editOutcome&&<><NotesRichEditor value={outcome} onChange={setOutcome}/><button type="button" className="button primary" disabled={action.isPending} onClick={()=>action.mutate(async()=>{await api.savePublicMeetingOutcome(token,meeting.id,outcome);setEditOutcome(false)})}>Сохранить итог</button></>}</div>}
  {action.error&&<p className="form-error">{action.error.message}</p>}
 </article>
}
