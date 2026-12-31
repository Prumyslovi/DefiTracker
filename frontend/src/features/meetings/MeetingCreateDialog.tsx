import {useEffect,useState} from 'react'
import {createPortal} from 'react-dom'
import {useMutation} from '@tanstack/react-query'
import {CalendarClock,Plus,Users,X} from 'lucide-react'
import {DateTimePicker} from '../../shared/ui/DateTimePicker'
import {AppSelect} from '../../shared/ui/AppSelect'
import {UserAvatar} from '../../shared/ui/UserAvatar'
import {NotesRichEditor} from '../notes/NotesRichEditor'
import {modalExitDelay} from '../../shared/lib/motion'
import type {MeetingCreateInput,MeetingLocationType,MeetingPersonOption} from '../../types'

export function localDateTime(date:Date){
 const pad=(value:number)=>String(value).padStart(2,'0')
 return date.getFullYear()+'-'+pad(date.getMonth()+1)+'-'+pad(date.getDate())+'T'+pad(date.getHours())+':'+pad(date.getMinutes())
}
function matches(person:MeetingPersonOption,search:string){
 return [person.last_name,person.first_name,person.department].filter(Boolean).join(' ').toLocaleLowerCase('ru-RU').includes(search.trim().toLocaleLowerCase('ru-RU'))
}
export function MeetingCreateDialog({internalOptions,submitterOptions,internalSelf='',submitterSelf='',onCreate,onCreated,onClose}:{internalOptions:MeetingPersonOption[];submitterOptions:MeetingPersonOption[];internalSelf?:string;submitterSelf?:string;onCreate:(input:MeetingCreateInput)=>Promise<{id:string}>;onCreated:(id:string)=>void;onClose:()=>void}){
 const [closing,setClosing]=useState(false)
 const requestClose=()=>{if(closing)return;setClosing(true);window.setTimeout(onClose,modalExitDelay())}
 const [title,setTitle]=useState('')
 const [purpose,setPurpose]=useState('')
 const [description,setDescription]=useState('')
 const [locationType,setLocationType]=useState<MeetingLocationType>('')
 const [locationDetails,setLocationDetails]=useState('')
 const [startsAt,setStartsAt]=useState(()=>localDateTime(new Date(Date.now()+3600000)))
 const [endsAt,setEndsAt]=useState(()=>localDateTime(new Date(Date.now()+7200000)))
 const [internalIDs,setInternalIDs]=useState<string[]>(internalSelf?[internalSelf]:[])
 const [submitterIDs,setSubmitterIDs]=useState<string[]>(submitterSelf?[submitterSelf]:[])
 const [participantSearch,setParticipantSearch]=useState('')
 const [externalParticipants,setExternalParticipants]=useState<MeetingCreateInput['external_participants']>([])
 const [showExternalFields,setShowExternalFields]=useState(false)
 const [externalDraft,setExternalDraft]=useState({company:'',first_name:'',last_name:'',contact:''})
 const create=useMutation({mutationFn:()=>onCreate({title,purpose,description,location_type:locationType,location_details:locationDetails,starts_at:new Date(startsAt).toISOString(),ends_at:new Date(endsAt).toISOString(),internal_participant_ids:internalIDs,submitter_ids:submitterIDs,external_participants:externalParticipants}),onSuccess:meeting=>{setClosing(true);window.setTimeout(()=>onCreated(meeting.id),modalExitDelay())}})
 useEffect(()=>{create.reset()},[startsAt,endsAt,internalIDs,submitterIDs])
 useEffect(()=>{const overflow=document.body.style.overflow;document.body.style.overflow='hidden';const key=(event:KeyboardEvent)=>{if(event.key==='Escape'&&!create.isPending)requestClose()};document.addEventListener('keydown',key);return()=>{document.body.style.overflow=overflow;document.removeEventListener('keydown',key)}},[onClose,create.isPending,closing])
 function addExternal(){
  const first_name=externalDraft.first_name.trim(),last_name=externalDraft.last_name.trim()
  if(!first_name||!last_name)return
  setExternalParticipants(items=>[...items,{...externalDraft,first_name,last_name}])
  setExternalDraft({company:'',first_name:'',last_name:'',contact:''});setShowExternalFields(false)
 }
 return createPortal(<div className={"modal-backdrop meeting-create-backdrop"+(closing?" closing":"")} onMouseDown={e=>{if(e.target===e.currentTarget&&!create.isPending)requestClose()}}><section className={"meeting-create-panel"+(closing?" closing":"")} role="dialog" aria-modal="true" aria-labelledby="meeting-create-title">
   <header className="meeting-modal-header"><div className="meeting-modal-icon"><CalendarClock size={19}/></div><div><span className="eyebrow">КАЛЕНДАРЬ КОМАНДЫ</span><h2 id="meeting-create-title">Новая встреча</h2><p>Заполните детали и выберите, кого пригласить.</p></div><button type="button" className="icon-btn" onClick={requestClose} aria-label="Закрыть"><X size={18}/></button></header>
   <div className="meeting-modal-body"><div className="meeting-form-grid">
    <label className="meeting-form-wide">Название встречи<input autoFocus value={title} maxLength={255} onChange={e=>setTitle(e.target.value)} placeholder="Например, согласование требований"/></label>
    <label className="meeting-form-wide">Цель встречи<input value={purpose} maxLength={5000} onChange={e=>setPurpose(e.target.value)} placeholder="Какой результат нужно получить?"/></label>
    <div className="meeting-form-wide meeting-time-fields"><label>Начало<DateTimePicker value={startsAt} onChange={setStartsAt}/></label><label>Окончание<DateTimePicker value={endsAt} min={startsAt} onChange={setEndsAt}/></label></div>
    <div className="meeting-form-wide meeting-time-fields"><label>Где (необязательно)<AppSelect value={locationType} onChange={e=>{setLocationType(e.target.value as MeetingLocationType);setLocationDetails('')}}><option value="">Не указано</option><option value="place">Место</option><option value="call">Звонок</option><option value="video">Видеоконференция</option></AppSelect></label>{locationType&&<label>{locationType==='place'?'Кабинет или площадка':locationType==='video'?'Ссылка на ВКС':'Номер или способ связи'}<input value={locationDetails} maxLength={1000} onChange={e=>setLocationDetails(e.target.value)}/></label>}</div>
    <div className="meeting-form-wide meeting-description-editor"><b>Повестка и описание</b><NotesRichEditor value={description} onChange={value=>setDescription(value.slice(0,50000))}/></div>
    <section className="meeting-form-wide meeting-participant-picker"><div className="meeting-picker-heading"><div><b>Участники</b><small>Выбрано: {internalIDs.length+submitterIDs.length}</small></div><Users size={17}/></div>
     <input className="meeting-picker-search" aria-label="Поиск участников" placeholder="Поиск по имени или отделу…" value={participantSearch} onChange={e=>setParticipantSearch(e.target.value)}/>
     <div className="meeting-picker-list">
      {internalOptions.filter(p=>matches(p,participantSearch)).map(person=><label className="meeting-person-option" key={'internal-'+person.id}><input type="checkbox" disabled={person.id===internalSelf} checked={internalIDs.includes(person.id)} onChange={e=>setInternalIDs(ids=>e.target.checked?[...new Set([...ids,person.id])]:ids.filter(id=>id!==person.id))}/><UserAvatar user={person} small/><span className="meeting-person-name"><b>{person.last_name} {person.first_name}</b><small>{person.id===internalSelf?'Организатор · вы':'Сотрудник команды'}</small></span></label>)}
      {submitterOptions.filter(p=>matches(p,participantSearch)).map(person=><label className="meeting-person-option" key={'submitter-'+person.id}><input type="checkbox" disabled={person.id===submitterSelf} checked={submitterIDs.includes(person.id)} onChange={e=>setSubmitterIDs(ids=>e.target.checked?[...new Set([...ids,person.id])]:ids.filter(id=>id!==person.id))}/><span className="meeting-person-avatar submitter">{person.last_name[0]}{person.first_name[0]}</span><span className="meeting-person-name"><b>{person.last_name} {person.first_name}</b><small>{person.id===submitterSelf?'Организатор · вы':['Сотрудник Helpdesk',person.department].filter(Boolean).join(' · ')}</small></span></label>)}
      {!internalOptions.some(p=>matches(p,participantSearch))&&!submitterOptions.some(p=>matches(p,participantSearch))&&<p className="meeting-picker-empty">Участники не найдены.</p>}
     </div>
    </section>
    <section className="meeting-form-wide meeting-external-editor"><div className="meeting-picker-heading"><div><b>Внешние участники</b><small>Необязательно · участники без учётной записи</small></div><Users size={17}/></div>{externalParticipants.map((person,index)=><div className="meeting-external-chip" key={person.first_name+'-'+person.last_name+'-'+index}><span>{person.company&&person.company+' · '}{person.first_name} {person.last_name}{person.contact&&' · '+person.contact}</span><button type="button" className="icon-btn" onClick={()=>setExternalParticipants(items=>items.filter((_,i)=>i!==index))} aria-label="Удалить внешнего участника"><X size={13}/></button></div>)}{showExternalFields?<div className="meeting-external-form"><div className="meeting-external-fields"><label>Фамилия<input autoFocus value={externalDraft.last_name} onChange={e=>setExternalDraft(v=>({...v,last_name:e.target.value}))}/></label><label>Имя<input value={externalDraft.first_name} onChange={e=>setExternalDraft(v=>({...v,first_name:e.target.value}))}/></label><label>Компания<input value={externalDraft.company} onChange={e=>setExternalDraft(v=>({...v,company:e.target.value}))}/></label><label>Телефон или почта<input value={externalDraft.contact} onChange={e=>setExternalDraft(v=>({...v,contact:e.target.value}))}/></label></div><div className="meeting-external-form-actions"><button type="button" className="button secondary" onClick={()=>{setShowExternalFields(false);setExternalDraft({company:'',first_name:'',last_name:'',contact:''})}}>Отмена</button><button type="button" className="button primary" onClick={addExternal} disabled={!externalDraft.first_name.trim()||!externalDraft.last_name.trim()}><Plus size={14}/>Добавить участника</button></div></div>:<button type="button" className="button secondary meeting-add-external" onClick={()=>setShowExternalFields(true)}><Plus size={15}/>Добавить внешнего участника</button>}</section>
   </div></div>
   {create.error&&<p className="form-error meeting-create-error" role="alert">{create.error.message}</p>}
   <footer className="meeting-modal-footer"><span>Участников: {internalIDs.length+submitterIDs.length+externalParticipants.length}</span><div><button type="button" className="button secondary" onClick={requestClose}>Отмена</button><button type="button" className="button primary" disabled={!title.trim()||!startsAt||!endsAt||new Date(startsAt).getTime()<=Date.now()||new Date(endsAt)<=new Date(startsAt)||new Date(endsAt).getTime()-new Date(startsAt).getTime()>86400000||showExternalFields||create.isPending||closing} onClick={()=>create.mutate()}>{create.isPending?'Создаём…':'Создать встречу'}</button></div></footer>
  </section></div>,document.querySelector('.public-helpdesk-shell')??document.body)
}
