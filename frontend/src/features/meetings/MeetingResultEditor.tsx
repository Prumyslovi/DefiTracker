import {useEffect,useState} from 'react'
import {useMutation} from '@tanstack/react-query'
import type {Meeting,PublicMeeting} from '../../types'
import {NotesRichEditor} from '../notes/NotesRichEditor'
import {NoteBody} from '../notes/NotesWindowHost'
import {MeetingParticipants,type ParticipantType} from './MeetingParticipants'
type Result={outcome?:string;attendance:Array<{participant_type:ParticipantType;participant_id:string;attended:boolean}>}
export function MeetingResultEditor({meeting,organizer,save,onSaved,onApprove}:{meeting:Meeting|PublicMeeting;organizer:boolean;save:(input:Result)=>Promise<void>;onSaved:()=>void;onApprove?:(type:'internal'|'submitter',id:string)=>void}){
 const started=Date.parse(meeting.starts_at)<=Date.now(),finished=Date.parse(meeting.ends_at)<=Date.now()
 const [editing,setEditing]=useState(false),[outcome,setOutcome]=useState(meeting.outcome??''),[draft,setDraft]=useState<Record<string,boolean>>({})
 useEffect(()=>{setEditing(false);setDraft({});setOutcome(meeting.outcome??'')},[meeting.id])
 const mutation=useMutation({mutationFn:()=>save({...(finished?{outcome}:{}),attendance:Object.entries(draft).map(([key,attended])=>{const [participant_type,participant_id]=key.split(':');return {participant_type:participant_type as ParticipantType,participant_id,attended}})}),onSuccess:()=>{setEditing(false);setDraft({});onSaved()}})
 const editable=organizer&&started&&meeting.status!=='cancelled'
 const all=()=>{const entries:Record<string,boolean>={};meeting.internal_participants.forEach(p=>{entries['internal:'+p.user_id]=true});meeting.submitter_participants.forEach(p=>{entries['submitter:'+p.submitter_id]=true});meeting.external_participants.forEach(p=>{entries['external:'+p.id]=true});setDraft(entries)}
 return <section className="meeting-results">
  {editable&&<button type="button" className="button secondary" onClick={()=>{setEditing(v=>!v);setDraft({});setOutcome(meeting.outcome??'')}}>{editing?'Отмена':'Отметить присутствие и итог'}</button>}
  <MeetingParticipants meeting={meeting} visible={'is_participant' in meeting?meeting.is_participant:true} started={started} busy={mutation.isPending} onApprove={onApprove} draft={draft} onAttendance={editing?(type,id,attended)=>setDraft(current=>({...current,[type+':'+id]:attended})):undefined} onAll={editing?all:undefined}/>
  {finished&&<section className="meeting-outcome-section"><h3>Итог встречи</h3>{editing?<NotesRichEditor value={outcome} onChange={setOutcome}/>:meeting.outcome?<NoteBody content={meeting.outcome} onOpen={(kind,id)=>window.dispatchEvent(new CustomEvent('defitracker:open-'+kind,{detail:{id}}))}/>:<p className="muted">Итог пока не заполнен.</p>}</section>}
  {editing&&<button type="button" className="button primary" disabled={mutation.isPending} onClick={()=>mutation.mutate()}>{mutation.isPending?'Сохраняем…':'Сохранить'}</button>}
  {mutation.error&&<p className="form-error">Не удалось сохранить результат встречи. Проверьте данные и повторите попытку.</p>}
 </section>
}
