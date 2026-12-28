import {useEffect,useMemo,useState} from 'react'
import {createPortal} from 'react-dom'
import {useMutation,useQuery,useQueryClient} from '@tanstack/react-query'
import {CalendarClock,Check,Clock,Plus,Users,X,Save} from 'lucide-react'
import {NotesRichEditor} from '../notes/NotesRichEditor'
import {NoteBody} from '../notes/NotesWindowHost'
import {useSearchParams} from 'react-router-dom'
import {api} from '../../api'
import type {Meeting,MeetingCreateInput,MeetingResponseInput,User} from '../../types'
import {PageHeading} from '../../shared/ui/PageHeading'
import {DateTimePicker} from '../../shared/ui/DateTimePicker'

function localDateTime(date:Date){
 const pad=(value:number)=>String(value).padStart(2,'0')
 return date.getFullYear()+'-'+pad(date.getMonth()+1)+'-'+pad(date.getDate())+'T'+pad(date.getHours())+':'+pad(date.getMinutes())
}
function formatMeetingTime(value:string){return new Date(value).toLocaleString('ru-RU',{dateStyle:'medium',timeStyle:'short'})}
const responseLabels={pending:'Ожидает ответа',attending:'Участие подтверждено',not_attending:'Не участвует',time_proposed:'Предложено другое время'}

export function MeetingsPage({user}:{user:User}){
 const qc=useQueryClient()
 const [searchParams,setSearchParams]=useSearchParams()
 const selectedId=searchParams.get('meeting')??''
 const [showCreate,setShowCreate]=useState(false)
 const [title,setTitle]=useState('')
 const [purpose,setPurpose]=useState('')
 const [description,setDescription]=useState('')
 const [startsAt,setStartsAt]=useState(()=>localDateTime(new Date(Date.now()+60*60*1000)))
 const [endsAt,setEndsAt]=useState(()=>localDateTime(new Date(Date.now()+120*60*1000)))
 const [internalIDs,setInternalIDs]=useState<string[]>([user.id])
 const [submitterIDs,setSubmitterIDs]=useState<string[]>([])
 const [externalParticipants,setExternalParticipants]=useState<MeetingCreateInput['external_participants']>([])
 const [showExternalFields,setShowExternalFields]=useState(false)
 const [externalDraft,setExternalDraft]=useState({company:'',first_name:'',last_name:'',contact:''})
 const [responseMeeting,setResponseMeeting]=useState('')
 const [showReschedule,setShowReschedule]=useState(false)
 const [rescheduleStart,setRescheduleStart]=useState('')
 const [rescheduleEnd,setRescheduleEnd]=useState('')
 const [proposedStart,setProposedStart]=useState('')
 const [proposedEnd,setProposedEnd]=useState('')
 const [responseComment,setResponseComment]=useState('')
 const [outcomeDraft,setOutcomeDraft]=useState('')
 const [showOutcomeEditor,setShowOutcomeEditor]=useState(false)
 const meetings=useQuery({queryKey:['meetings'],queryFn:api.meetings})
 const directory=useQuery({queryKey:['directory'],queryFn:api.directory})
 const submitters=useQuery({queryKey:['meeting-submitters'],queryFn:api.meetingSubmitters})
 const selected=useMemo(()=>meetings.data?.items.find(item=>item.id===selectedId),[meetings.data,selectedId])
 useEffect(()=>{setOutcomeDraft(selected?.outcome??'');setShowOutcomeEditor(false)},[selected?.id,selected?.outcome])
 useEffect(()=>{if(selectedId&&!meetings.isLoading&&!selected)setSearchParams({}, {replace:true})},[selectedId,meetings.isLoading,selected,setSearchParams])
 const create=useMutation({mutationFn:()=>api.createMeeting({title,purpose,description,starts_at:new Date(startsAt).toISOString(),ends_at:new Date(endsAt).toISOString(),internal_participant_ids:internalIDs,submitter_ids:submitterIDs,external_participants:externalParticipants}),onSuccess:meeting=>{qc.invalidateQueries({queryKey:['meetings']});qc.invalidateQueries({queryKey:['dashboard-meetings']});qc.invalidateQueries({queryKey:['dashboard']});qc.invalidateQueries({queryKey:['notifications']});setShowCreate(false);setTitle('');setPurpose('');setDescription('');setSubmitterIDs([]);setExternalParticipants([]);setShowExternalFields(false);setSearchParams({meeting:meeting.id})}})
 const respond=useMutation({mutationFn:({id,input}:{id:string;input:MeetingResponseInput})=>api.respondMeeting(id,input),onSuccess:()=>{qc.invalidateQueries({queryKey:['meetings']});qc.invalidateQueries({queryKey:['dashboard-meetings']});qc.invalidateQueries({queryKey:['dashboard']});qc.invalidateQueries({queryKey:['notifications']});setResponseMeeting('');setProposedStart('');setProposedEnd('');setResponseComment('')}})
 const acceptProposal=useMutation({mutationFn:({type,participantId}:{type:'internal'|'submitter';participantId:string})=>api.acceptMeetingProposal(selectedId,type,participantId),onSuccess:()=>{qc.invalidateQueries({queryKey:['meetings']});qc.invalidateQueries({queryKey:['dashboard-meetings']});qc.invalidateQueries({queryKey:['dashboard']});qc.invalidateQueries({queryKey:['notifications']})}})
 const reschedule=useMutation({mutationFn:({id,input}:{id:string;input:{starts_at:string;ends_at:string}})=>api.rescheduleMeeting(id,input),onSuccess:()=>{qc.invalidateQueries({queryKey:['meetings']});qc.invalidateQueries({queryKey:['dashboard-meetings']});qc.invalidateQueries({queryKey:['dashboard']});qc.invalidateQueries({queryKey:['notifications']});setShowReschedule(false)}})
 const saveOutcome=useMutation({mutationFn:()=>api.saveMeetingOutcome(selectedId,outcomeDraft),onSuccess:()=>{qc.invalidateQueries({queryKey:['meetings']});setShowOutcomeEditor(false)}})
 const meetingFinished=(meeting:Meeting)=>new Date(meeting.ends_at).getTime()<=Date.now()
 const canRespond=(meeting:Meeting)=>meeting.status==='scheduled'&&new Date(meeting.starts_at).getTime()>Date.now()&&!meetingFinished(meeting)&&meeting.internal_participants.some(p=>p.user_id===user.id)
 const canApprove=(meeting:Meeting)=>meeting.status==='scheduled'&&new Date(meeting.starts_at).getTime()>Date.now()&&!meetingFinished(meeting)&&meeting.created_by===user.id
 const canEditOutcome=(meeting:Meeting)=>meeting.status==='scheduled'&&meetingFinished(meeting)&&meeting.created_by===user.id
 function beginProposal(meeting:Meeting){setShowReschedule(false);setResponseMeeting(meeting.id);setProposedStart(localDateTime(new Date(meeting.starts_at)));setProposedEnd(localDateTime(new Date(meeting.ends_at)));setResponseComment('')}
 function beginReschedule(meeting:Meeting){setResponseMeeting('');setShowReschedule(true);setRescheduleStart(localDateTime(new Date(meeting.starts_at)));setRescheduleEnd(localDateTime(new Date(meeting.ends_at)))}
 function sendResponse(meeting:Meeting,response:MeetingResponseInput['response']){
  respond.mutate({id:meeting.id,input:{response,comment:responseComment.trim(),...(response==='time_proposed'?{proposed_start_at:new Date(proposedStart).toISOString(),proposed_end_at:new Date(proposedEnd).toISOString()}:{})}})
 }
 function addExternal(){
  const first_name=externalDraft.first_name.trim(),last_name=externalDraft.last_name.trim()
  if(!first_name||!last_name)return
  setExternalParticipants(items=>[...items,{...externalDraft,first_name,last_name}])
  setExternalDraft({company:'',first_name:'',last_name:'',contact:''})
  setShowExternalFields(false)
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
  {showCreate&&createPortal(<div className="modal-backdrop meeting-create-backdrop" onMouseDown={e=>{if(e.target===e.currentTarget)setShowCreate(false)}}><section className="meeting-create-panel" role="dialog" aria-modal="true" aria-labelledby="meeting-create-title">
   <header className="meeting-modal-header"><div className="meeting-modal-icon"><CalendarClock size={19}/></div><div><span className="eyebrow">КАЛЕНДАРЬ КОМАНДЫ</span><h2 id="meeting-create-title">Новая встреча</h2><p>Заполните детали и выберите, кого пригласить.</p></div><button type="button" className="icon-btn" onClick={()=>setShowCreate(false)} aria-label="Закрыть"><X size={18}/></button></header>
   <div className="meeting-modal-body"><div className="meeting-form-grid">
    <label className="meeting-form-wide">Название встречи<input autoFocus value={title} maxLength={255} onChange={e=>setTitle(e.target.value)} placeholder="Например, согласование требований"/></label>
    <label className="meeting-form-wide">Цель встречи<input value={purpose} maxLength={5000} onChange={e=>setPurpose(e.target.value)} placeholder="Какой результат нужно получить?"/></label>
    <div className="meeting-form-wide meeting-time-fields"><label>Начало<DateTimePicker value={startsAt} onChange={setStartsAt}/></label><label>Окончание<DateTimePicker value={endsAt} min={startsAt} onChange={setEndsAt}/></label></div>
    <label className="meeting-form-wide">Повестка и описание<textarea rows={3} value={description} maxLength={50000} onChange={e=>setDescription(e.target.value)} placeholder="Темы для обсуждения и дополнительные сведения"/></label>
    <section className="meeting-participant-picker"><div className="meeting-picker-heading"><div><b>Сотрудники</b><small>Выбрано: {internalIDs.length}</small></div><Users size={17}/></div><div className="meeting-picker-list">{(directory.data?.items??[]).map(person=><label className="meeting-person-option" key={person.id}><input type="checkbox" checked={internalIDs.includes(person.id)} onChange={e=>setInternalIDs(ids=>e.target.checked?[...new Set([...ids,person.id])]:ids.filter(id=>id!==person.id))}/><span className="meeting-person-avatar">{person.first_name[0]}{person.last_name[0]}</span><span className="meeting-person-name"><b>{person.first_name} {person.last_name}</b><small>{person.id===user.id?'Организатор · вы':'Сотрудник команды'}</small></span></label>)}</div></section>
    <section className="meeting-participant-picker"><div className="meeting-picker-heading"><div><b>Заявители Helpdesk</b><small>Приглашение появится в личном кабинете</small></div><Users size={17}/></div><div className="meeting-picker-list">{(submitters.data?.items??[]).map(person=><label className="meeting-person-option" key={person.id}><input type="checkbox" checked={submitterIDs.includes(person.id)} onChange={e=>setSubmitterIDs(ids=>e.target.checked?[...new Set([...ids,person.id])]:ids.filter(id=>id!==person.id))}/><span className="meeting-person-avatar submitter">{person.first_name[0]}{person.last_name[0]}</span><span className="meeting-person-name"><b>{person.first_name} {person.last_name}</b><small>{person.department}</small></span></label>)}{(submitters.data?.items??[]).length===0&&<p className="meeting-picker-empty">Нет активных заявителей Helpdesk.</p>}</div></section>
    <section className="meeting-form-wide meeting-external-editor"><div className="meeting-picker-heading"><div><b>Внешние участники</b><small>Необязательно · участники без учётной записи</small></div><Users size={17}/></div>{externalParticipants.map((person,index)=><div className="meeting-external-chip" key={person.first_name+'-'+person.last_name+'-'+index}><span>{person.company&&person.company+' · '}{person.last_name} {person.first_name}{person.contact&&' · '+person.contact}</span><button type="button" className="icon-btn" onClick={()=>setExternalParticipants(items=>items.filter((_,i)=>i!==index))} aria-label="Удалить внешнего участника"><X size={13}/></button></div>)}{showExternalFields?<div className="meeting-external-form"><div className="meeting-external-fields"><label>Фамилия<input autoFocus value={externalDraft.last_name} onChange={e=>setExternalDraft(v=>({...v,last_name:e.target.value}))}/></label><label>Имя<input value={externalDraft.first_name} onChange={e=>setExternalDraft(v=>({...v,first_name:e.target.value}))}/></label><label>Компания<input value={externalDraft.company} onChange={e=>setExternalDraft(v=>({...v,company:e.target.value}))}/></label><label>Телефон или почта<input value={externalDraft.contact} onChange={e=>setExternalDraft(v=>({...v,contact:e.target.value}))}/></label></div><div className="meeting-external-form-actions"><button type="button" className="button secondary" onClick={()=>{setShowExternalFields(false);setExternalDraft({company:'',first_name:'',last_name:'',contact:''})}}>Отмена</button><button type="button" className="button primary" onClick={addExternal} disabled={!externalDraft.first_name.trim()||!externalDraft.last_name.trim()}><Plus size={14}/>Добавить участника</button></div></div>:<button type="button" className="button secondary meeting-add-external" onClick={()=>setShowExternalFields(true)}><Plus size={15}/>Добавить внешнего участника</button>}</section>
   </div>{create.error&&<p className="form-error meeting-create-error">Не удалось создать встречу. Проверьте даты и список участников.</p>}</div>
   <footer className="meeting-modal-footer"><span>Участников: {internalIDs.length+submitterIDs.length+externalParticipants.length}</span><div><button type="button" className="button secondary" onClick={()=>setShowCreate(false)}>Отмена</button><button type="button" className="button primary" disabled={!title.trim()||!startsAt||!endsAt||new Date(endsAt)<=new Date(startsAt)||create.isPending} onClick={()=>create.mutate()}>{create.isPending?'Создаём…':'Создать встречу'}</button></div></footer>
  </section></div>,document.body)}
  <div className="meetings-layout">
   <section className="panel meetings-list-panel"><div className="panel-heading"><h2>Все встречи</h2><span>{meetings.data?.items.length??0}</span></div>
    {meetings.isLoading?<p className="muted">Загружаем встречи…</p>:meetings.error?<p className="form-error">Не удалось загрузить встречи.</p>:(meetings.data?.items??[]).length===0?<p className="muted">Пока нет встреч.</p>:(meetings.data?.items??[]).map(meeting=><button type="button" className={'meeting-list-item'+(selectedId===meeting.id?' active':'')+(new Date(meeting.starts_at)<=new Date()&&new Date(meeting.ends_at)>new Date()?' is-started':new Date(meeting.starts_at)>new Date()&&new Date(meeting.starts_at).getTime()-Date.now()<=2*60*60*1000?' is-soon':'')} key={meeting.id} onClick={()=>setSearchParams({meeting:meeting.id})}><b><CalendarClock size={14}/>{meeting.is_participant?meeting.title:'Встреча'}</b><span><CalendarClock size={13}/>{formatMeetingTime(meeting.starts_at)}</span><small>{meeting.internal_participants.length+meeting.submitter_participants.length+meeting.external_participants.length} участников</small></button>)}
   </section>
   <section className="panel meeting-detail-panel">
    {!selected?<div className="meeting-empty"><CalendarClock size={26}/><b>Выберите встречу</b><span>Или создайте новую, чтобы отправить приглашения.</span></div>:<>
     <div className="panel-heading"><div><h2>{selected.is_participant?selected.title:'Встреча'}</h2>{selected.is_participant&&selected.purpose&&<p className="muted">{selected.purpose}</p>}</div>{selected.is_participant&&<span className="meeting-status">{new Date(selected.starts_at)<=new Date()&&new Date(selected.ends_at)>new Date()?'Идёт':new Date(selected.ends_at)<=new Date()?'Завершена':selected.status==='scheduled'?'Запланирована':'Отменена'}</span>}</div>
     <div className="meeting-time-card"><Clock size={16}/><div><b>{formatMeetingTime(selected.starts_at)} — {formatMeetingTime(selected.ends_at)}</b><small>{Math.round((new Date(selected.ends_at).getTime()-new Date(selected.starts_at).getTime())/60000)} мин.</small></div></div>
     {selected.is_participant&&selected.description&&<p className="meeting-description">{selected.description}</p>}
     {canApprove(selected)&&<div className="meeting-response-actions"><b>Управление временем</b><div><button type="button" className="button secondary" onClick={()=>beginReschedule(selected)}>Изменить время встречи</button></div></div>}
     {showReschedule&&canApprove(selected)&&<div className="meeting-proposal-form"><label>Новое начало<input type="datetime-local" value={rescheduleStart} onChange={e=>setRescheduleStart(e.target.value)}/></label><label>Новое окончание<input type="datetime-local" value={rescheduleEnd} min={rescheduleStart} onChange={e=>setRescheduleEnd(e.target.value)}/></label><div><button type="button" className="button secondary" onClick={()=>setShowReschedule(false)}>Отмена</button><button type="button" className="button primary" disabled={!rescheduleStart||!rescheduleEnd||new Date(rescheduleStart).getTime()<=Date.now()||new Date(rescheduleEnd)<=new Date(rescheduleStart)||new Date(rescheduleEnd).getTime()-new Date(rescheduleStart).getTime()>24*60*60*1000||reschedule.isPending} onClick={()=>reschedule.mutate({id:selected.id,input:{starts_at:new Date(rescheduleStart).toISOString(),ends_at:new Date(rescheduleEnd).toISOString()}})}>{reschedule.isPending?'Переносим…':'Перенести встречу'}</button></div></div>}
     <div className="meeting-participant-section"><h3><Users size={15}/> Внутренние участники</h3>{selected.internal_participants.map(person=><div className="meeting-participant-row" key={person.user_id}><span>{person.last_name} {person.first_name}{person.user_id===selected.created_by?' · организатор':''}</span>{selected.is_participant&&<span className={'meeting-response response-'+person.response}>{responseLabels[person.response]}</span>}{selected.is_participant&&person.response==='time_proposed'&&person.proposed_start_at&&<small>Предлагает: {formatMeetingTime(person.proposed_start_at)} — {person.proposed_end_at?formatMeetingTime(person.proposed_end_at):''}</small>}{canApprove(selected)&&person.response==='time_proposed'&&<button type="button" className="button secondary small" disabled={acceptProposal.isPending} onClick={()=>acceptProposal.mutate({type:'internal',participantId:person.user_id})}>Одобрить перенос</button>}</div>)}</div>
     {selected.submitter_participants.length>0&&<div className="meeting-participant-section"><h3>Заявители Helpdesk</h3>{selected.submitter_participants.map(person=><div className="meeting-participant-row" key={person.submitter_id}><span>{person.last_name} {person.first_name} · {person.department}</span>{selected.is_participant&&<span className={'meeting-response response-'+person.response}>{responseLabels[person.response]}</span>}{selected.is_participant&&person.response==='time_proposed'&&person.proposed_start_at&&<small>Предлагает: {formatMeetingTime(person.proposed_start_at)} — {person.proposed_end_at?formatMeetingTime(person.proposed_end_at):''}</small>}{canApprove(selected)&&person.response==='time_proposed'&&<button type="button" className="button secondary small" disabled={acceptProposal.isPending} onClick={()=>acceptProposal.mutate({type:'submitter',participantId:person.submitter_id})}>Одобрить перенос</button>}</div>)}</div>}
     {selected.external_participants.length>0&&<div className="meeting-participant-section"><h3>Внешние участники</h3>{selected.external_participants.map(person=><div className="meeting-participant-row" key={person.id}><span>{person.company&&person.company+' · '}{person.last_name} {person.first_name}</span>{selected.is_participant&&<small>{person.contact||'Контакт не указан'} · без подтверждения участия</small>}</div>)}</div>}
     {selected.is_participant&&selected.outcome&&<div className="meeting-outcome-section"><h3>Итог встречи</h3><NoteBody content={selected.outcome} onOpen={()=>{}}/></div>}
     {canEditOutcome(selected)&&<div className="meeting-outcome-editor"><div className="meeting-response-actions"><b>Итог встречи</b><button type="button" className="button secondary" onClick={()=>setShowOutcomeEditor(value=>!value)}>{showOutcomeEditor?'Свернуть редактор':selected.outcome?'Изменить итог':'Заполнить итог'}</button></div>{showOutcomeEditor&&<><NotesRichEditor value={outcomeDraft} onChange={setOutcomeDraft}/><div className="meeting-proposal-form"><button type="button" className="button primary" disabled={saveOutcome.isPending} onClick={()=>saveOutcome.mutate()}><Save size={14}/>{saveOutcome.isPending?'Сохраняем…':'Сохранить итог'}</button></div>{saveOutcome.error&&<p className="form-error">Не удалось сохранить итог встречи.</p>}</>}</div>}
     {canRespond(selected)&&<div className="meeting-response-actions"><b>Ваш ответ</b><div><button className="button primary" disabled={respond.isPending} onClick={()=>sendResponse(selected,'attending')}><Check size={14}/> Иду</button><button className="button secondary" disabled={respond.isPending} onClick={()=>sendResponse(selected,'not_attending')}>Не иду</button><button className="button secondary" onClick={()=>beginProposal(selected)}>Предложить другое время</button></div></div>}
     {canRespond(selected)&&responseMeeting===selected.id&&<div className="meeting-proposal-form"><label>Предлагаемое начало<input type="datetime-local" value={proposedStart} onChange={e=>setProposedStart(e.target.value)}/></label><label>Предлагаемое окончание<input type="datetime-local" value={proposedEnd} min={proposedStart} onChange={e=>setProposedEnd(e.target.value)}/></label><label>Комментарий<input value={responseComment} onChange={e=>setResponseComment(e.target.value)} maxLength={2000}/></label><div><button className="button secondary" onClick={()=>setResponseMeeting('')}>Отмена</button><button className="button primary" disabled={!proposedStart||!proposedEnd||new Date(proposedStart).getTime()<=Date.now()||new Date(proposedEnd)<=new Date(proposedStart)||respond.isPending} onClick={()=>sendResponse(selected,'time_proposed')}>Отправить предложение</button></div></div>}
     {(respond.error||acceptProposal.error||reschedule.error)&&<p className="form-error">Не удалось сохранить действие. Обновите список встреч.</p>}
    </>}
   </section>
  </div>
 </div>
}
