import {useEffect,useMemo,useState} from 'react'
import {useMutation,useQuery,useQueryClient} from '@tanstack/react-query'
import {CalendarClock,Check,Clock,Plus,Save} from 'lucide-react'
import {NotesRichEditor} from '../notes/NotesRichEditor'
import {NoteBody} from '../notes/NotesWindowHost'
import {useSearchParams} from 'react-router-dom'
import {api} from '../../api'
import type {Meeting,MeetingResponseInput,User} from '../../types'
import {PageHeading} from '../../shared/ui/PageHeading'
import {DateTimePicker} from '../../shared/ui/DateTimePicker'
import {MeetingCreateDialog,localDateTime} from './MeetingCreateDialog'
import {MeetingLocation} from './MeetingLocation'
import {MeetingParticipants} from './MeetingParticipants'

function formatMeetingTime(value:string){return new Date(value).toLocaleString('ru-RU',{dateStyle:'medium',timeStyle:'short'})}

export function MeetingsPage({user}:{user:User}){
 const qc=useQueryClient()
 const [searchParams,setSearchParams]=useSearchParams()
 const selectedId=searchParams.get('meeting')??''
 const [showCreate,setShowCreate]=useState(false)
 const [responseMeeting,setResponseMeeting]=useState('')
 const [showReschedule,setShowReschedule]=useState(false)
 const [rescheduleStart,setRescheduleStart]=useState('')
 const [rescheduleEnd,setRescheduleEnd]=useState('')
 const [proposedStart,setProposedStart]=useState('')
 const [proposedEnd,setProposedEnd]=useState('')
 const [responseComment,setResponseComment]=useState('')
 const [outcomeDraft,setOutcomeDraft]=useState('')
 const [showOutcomeEditor,setShowOutcomeEditor]=useState(false)
 const meetings=useQuery({queryKey:['meetings'],queryFn:api.meetings,refetchInterval:30000})
 const directory=useQuery({queryKey:['directory'],queryFn:api.directory})
 const submitters=useQuery({queryKey:['meeting-submitters'],queryFn:api.meetingSubmitters})
 const selected=useMemo(()=>meetings.data?.items.find(item=>item.id===selectedId),[meetings.data,selectedId])
 useEffect(()=>{setOutcomeDraft(selected?.outcome??'');setShowOutcomeEditor(false)},[selected?.id,selected?.outcome])
 useEffect(()=>{if(selectedId&&!meetings.isLoading&&!selected)setSearchParams({}, {replace:true})},[selectedId,meetings.isLoading,selected,setSearchParams])
 const respond=useMutation({mutationFn:({id,input}:{id:string;input:MeetingResponseInput})=>api.respondMeeting(id,input),onSuccess:()=>{qc.invalidateQueries({queryKey:['meetings']});qc.invalidateQueries({queryKey:['dashboard-meetings']});qc.invalidateQueries({queryKey:['dashboard']});qc.invalidateQueries({queryKey:['notifications']});setResponseMeeting('');setProposedStart('');setProposedEnd('');setResponseComment('')}})
 const acceptProposal=useMutation({mutationFn:({type,participantId}:{type:'internal'|'submitter';participantId:string})=>api.acceptMeetingProposal(selectedId,type,participantId),onSuccess:()=>{qc.invalidateQueries({queryKey:['meetings']});qc.invalidateQueries({queryKey:['dashboard-meetings']});qc.invalidateQueries({queryKey:['dashboard']});qc.invalidateQueries({queryKey:['notifications']})}})
 const reschedule=useMutation({mutationFn:({id,input}:{id:string;input:{starts_at:string;ends_at:string}})=>api.rescheduleMeeting(id,input),onSuccess:()=>{qc.invalidateQueries({queryKey:['meetings']});qc.invalidateQueries({queryKey:['dashboard-meetings']});qc.invalidateQueries({queryKey:['dashboard']});qc.invalidateQueries({queryKey:['notifications']});setShowReschedule(false)}})
 const saveOutcome=useMutation({mutationFn:()=>api.saveMeetingOutcome(selectedId,outcomeDraft),onSuccess:()=>{qc.invalidateQueries({queryKey:['meetings']});setShowOutcomeEditor(false)}})
 const saveAttendance=useMutation({mutationFn:({type,id,attended}:{type:'internal'|'submitter'|'external';id:string;attended:boolean})=>api.saveMeetingAttendance(selectedId,{participant_type:type,participant_id:id,attended}),onSuccess:()=>qc.invalidateQueries({queryKey:['meetings']})})
 const saveAllAttendance=useMutation({mutationFn:(meeting:Meeting)=>{const updates=[...meeting.internal_participants.map(person=>({participant_type:'internal' as const,participant_id:person.user_id,attended:true})),...meeting.submitter_participants.map(person=>({participant_type:'submitter' as const,participant_id:person.submitter_id,attended:true})),...meeting.external_participants.map(person=>({participant_type:'external' as const,participant_id:person.id,attended:true}))];return Promise.all(updates.map(input=>api.saveMeetingAttendance(meeting.id,input)))},onSettled:()=>qc.invalidateQueries({queryKey:['meetings']})})
 const meetingFinished=(meeting:Meeting)=>new Date(meeting.ends_at).getTime()<=Date.now()
 const canRespond=(meeting:Meeting)=>meeting.status==='scheduled'&&new Date(meeting.starts_at).getTime()>Date.now()&&!meetingFinished(meeting)&&meeting.internal_participants.some(p=>p.user_id===user.id)
 const canApprove=(meeting:Meeting)=>meeting.status==='scheduled'&&new Date(meeting.starts_at).getTime()>Date.now()&&!meetingFinished(meeting)&&meeting.created_by===user.id
 const canEditOutcome=(meeting:Meeting)=>meeting.status==='completed'&&meeting.created_by===user.id
 const canEditAttendance=(meeting:Meeting)=>meeting.created_by===user.id&&new Date(meeting.starts_at).getTime()<=Date.now()&&(meeting.status==='scheduled'||meeting.status==='completed')
 function beginProposal(meeting:Meeting){setShowReschedule(false);setResponseMeeting(meeting.id);setProposedStart(localDateTime(new Date(meeting.starts_at)));setProposedEnd(localDateTime(new Date(meeting.ends_at)));setResponseComment('')}
 function beginReschedule(meeting:Meeting){setResponseMeeting('');setShowReschedule(true);setRescheduleStart(localDateTime(new Date(meeting.starts_at)));setRescheduleEnd(localDateTime(new Date(meeting.ends_at)))}
 function sendResponse(meeting:Meeting,response:MeetingResponseInput['response']){
  respond.mutate({id:meeting.id,input:{response,comment:responseComment.trim(),...(response==='time_proposed'?{proposed_start_at:new Date(proposedStart).toISOString(),proposed_end_at:new Date(proposedEnd).toISOString()}:{})}})
 }
 const allMeetings=meetings.data?.items??[]
 const now=new Date()
 const weekStart=new Date(now);weekStart.setDate(now.getDate()-(now.getDay()+6)%7);weekStart.setHours(0,0,0,0)
 const weekEnd=new Date(weekStart);weekEnd.setDate(weekStart.getDate()+5)
 const todayCount=allMeetings.filter(item=>new Date(item.starts_at).toDateString()===now.toDateString()).length
 const weekCount=allMeetings.filter(item=>new Date(item.starts_at)>=weekStart&&new Date(item.starts_at)<weekEnd).length
 return <div className="page-stack">
  <PageHeading title="Встречи" subtitle="Приглашения, ответы участников и предложения переноса"/>
  <div className="meeting-summary-grid"><article><span>Всего встреч</span><b>{allMeetings.length}</b></article><article><span>Сегодня</span><b>{todayCount}</b></article><article><span>На этой рабочей неделе</span><b>{weekCount}</b></article></div>
  <div className="meetings-toolbar"><button className="button primary" onClick={()=>setShowCreate(value=>!value)}><Plus size={15}/> Создать встречу</button></div>
  {showCreate&&<MeetingCreateDialog internalOptions={directory.data?.items??[]} submitterOptions={submitters.data?.items??[]} internalSelf={user.id} onCreate={api.createMeeting} onClose={()=>setShowCreate(false)} onCreated={id=>{qc.invalidateQueries({queryKey:['meetings']});qc.invalidateQueries({queryKey:['dashboard-meetings']});qc.invalidateQueries({queryKey:['dashboard']});qc.invalidateQueries({queryKey:['notifications']});setShowCreate(false);setSearchParams({meeting:id})}}/>}
  <div className="meetings-layout">
   <section className="panel meetings-list-panel"><div className="panel-heading"><h2>Все встречи</h2><span>{meetings.data?.items.length??0}</span></div>
    {meetings.isLoading?<p className="muted">Загружаем встречи…</p>:meetings.error?<p className="form-error">Не удалось загрузить встречи.</p>:(meetings.data?.items??[]).length===0?<p className="muted">Пока нет встреч.</p>:(meetings.data?.items??[]).map(meeting=><button type="button" className={'meeting-list-item'+(selectedId===meeting.id?' active':'')+(new Date(meeting.starts_at)<=new Date()&&new Date(meeting.ends_at)>new Date()?' is-started':new Date(meeting.starts_at)>new Date()&&new Date(meeting.starts_at).getTime()-Date.now()<=2*60*60*1000?' is-soon':'')} key={meeting.id} onClick={()=>setSearchParams(selectedId===meeting.id?{}:{meeting:meeting.id})}><b><CalendarClock size={14}/>{meeting.is_participant?meeting.title:'Встреча'}</b><span><CalendarClock size={13}/>{formatMeetingTime(meeting.starts_at)}</span><small>{meeting.internal_participants.length+meeting.submitter_participants.length+meeting.external_participants.length} участников</small></button>)}
   </section>
   <section className="panel meeting-detail-panel">
    {!selected?<div className="meeting-empty"><CalendarClock size={26}/><b>Выберите встречу</b><span>Или создайте новую, чтобы отправить приглашения.</span></div>:<>
     <div className="panel-heading"><div><h2>{selected.is_participant?selected.title:'Встреча'}</h2>{selected.is_participant&&selected.purpose&&<p className="muted">{selected.purpose}</p>}</div>{selected.is_participant&&<span className="meeting-status">{new Date(selected.starts_at)<=new Date()&&new Date(selected.ends_at)>new Date()?'Идёт':new Date(selected.ends_at)<=new Date()?'Завершена':selected.status==='scheduled'?'Запланирована':'Отменена'}</span>}</div>
     <div className="meeting-time-card"><Clock size={16}/><div><b>{formatMeetingTime(selected.starts_at)} — {formatMeetingTime(selected.ends_at)}</b><small>{Math.round((new Date(selected.ends_at).getTime()-new Date(selected.starts_at).getTime())/60000)} мин.</small></div></div>
     {selected.is_participant&&<MeetingLocation meeting={selected}/>}
     {selected.is_participant&&selected.description&&<p className="meeting-description">{selected.description}</p>}
     {canApprove(selected)&&<div className="meeting-response-actions"><b>Управление временем</b><div><button type="button" className="button secondary" onClick={()=>beginReschedule(selected)}>Изменить время встречи</button></div></div>}
     {showReschedule&&canApprove(selected)&&<div className="meeting-proposal-form"><label>Новое начало<DateTimePicker value={rescheduleStart} onChange={setRescheduleStart}/></label><label>Новое окончание<DateTimePicker value={rescheduleEnd} min={rescheduleStart} onChange={setRescheduleEnd}/></label><div><button type="button" className="button secondary" onClick={()=>setShowReschedule(false)}>Отмена</button><button type="button" className="button primary" disabled={!rescheduleStart||!rescheduleEnd||new Date(rescheduleStart).getTime()<=Date.now()||new Date(rescheduleEnd)<=new Date(rescheduleStart)||new Date(rescheduleEnd).getTime()-new Date(rescheduleStart).getTime()>24*60*60*1000||reschedule.isPending} onClick={()=>reschedule.mutate({id:selected.id,input:{starts_at:new Date(rescheduleStart).toISOString(),ends_at:new Date(rescheduleEnd).toISOString()}})}>{reschedule.isPending?'Переносим…':'Перенести встречу'}</button></div></div>}
     <MeetingParticipants meeting={selected} visible={selected.is_participant} started={new Date(selected.starts_at).getTime()<=Date.now()} busy={saveAttendance.isPending||saveAllAttendance.isPending||acceptProposal.isPending} onApprove={canApprove(selected)?(type,participantId)=>acceptProposal.mutate({type,participantId}):undefined} onAttendance={canEditAttendance(selected)?(type,id,attended)=>saveAttendance.mutate({type,id,attended}):undefined} onAll={canEditAttendance(selected)?()=>saveAllAttendance.mutate(selected):undefined}/>
     {(saveAttendance.error||saveAllAttendance.error)&&<p className="form-error">Не удалось сохранить все отметки. Проверьте обновлённый список.</p>}
     {selected.is_participant&&meetingFinished(selected)&&<section className="meeting-outcome-section"><div className="meeting-outcome-heading"><h3>📝 Итог встречи</h3>{canEditOutcome(selected)&&<button type="button" className="button secondary small" onClick={()=>setShowOutcomeEditor(value=>!value)}>{showOutcomeEditor?'Свернуть редактор':selected.outcome?'Изменить итог':'+ Заполнить итог'}</button>}</div>{selected.outcome?<NoteBody content={selected.outcome} onOpen={()=>{}}/>:<p className="meeting-outcome-empty">Итоги ещё не заполнены. Добавьте резюме или задачи для участников.</p>}{canEditOutcome(selected)&&showOutcomeEditor&&<><NotesRichEditor value={outcomeDraft} onChange={setOutcomeDraft}/><div className="meeting-proposal-form"><button type="button" className="button primary" disabled={saveOutcome.isPending} onClick={()=>saveOutcome.mutate()}><Save size={14}/>{saveOutcome.isPending?'Сохраняем…':'Сохранить итог'}</button></div>{saveOutcome.error&&<p className="form-error">Не удалось сохранить итог встречи.</p>}</>}</section>}
     {canRespond(selected)&&<div className="meeting-response-actions"><b>Ваш ответ</b><div><button className="button primary" disabled={respond.isPending} onClick={()=>sendResponse(selected,'attending')}><Check size={14}/> Буду</button><button className="button secondary" disabled={respond.isPending} onClick={()=>sendResponse(selected,'not_attending')}>Не буду</button><button className="button secondary" onClick={()=>beginProposal(selected)}>Предложить другое время</button></div></div>}
     {canRespond(selected)&&responseMeeting===selected.id&&<div className="meeting-proposal-form"><label>Предлагаемое начало<DateTimePicker value={proposedStart} onChange={setProposedStart}/></label><label>Предлагаемое окончание<DateTimePicker value={proposedEnd} min={proposedStart} onChange={setProposedEnd}/></label><label>Комментарий<input value={responseComment} onChange={e=>setResponseComment(e.target.value)} maxLength={2000}/></label><div><button className="button secondary" onClick={()=>setResponseMeeting('')}>Отмена</button><button className="button primary" disabled={!proposedStart||!proposedEnd||new Date(proposedStart).getTime()<=Date.now()||new Date(proposedEnd)<=new Date(proposedStart)||respond.isPending} onClick={()=>sendResponse(selected,'time_proposed')}>Отправить предложение</button></div></div>}
     {(respond.error||acceptProposal.error||reschedule.error)&&<p className="form-error">Не удалось сохранить действие. Обновите список встреч.</p>}
    </>}
   </section>
  </div>
 </div>
}
