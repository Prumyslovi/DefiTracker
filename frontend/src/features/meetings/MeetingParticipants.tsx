import type {Meeting,PublicMeeting,MeetingResponse} from '../../types'

export type ParticipantType='internal'|'submitter'|'external'
export const responseLabels:Record<MeetingResponse,string>={pending:'Ожидает ответа',attending:'Подтверждено',not_attending:'Не подтверждено',time_proposed:'Предложено другое время'}
type ParticipantRow={id:string;kind:ParticipantType;name:string;detail?:string;organizer:boolean;response?:MeetingResponse;attended:boolean|null;proposed_start_at?:string;proposed_end_at?:string}
type Props={
 meeting:Meeting|PublicMeeting;visible:boolean;started:boolean;busy?:boolean
 onApprove?:(type:'internal'|'submitter',id:string)=>void
 onAttendance?:(type:ParticipantType,id:string,attended:boolean)=>void
 onAll?:()=>void
 draft?:Record<string,boolean>
}
const time=(value:string)=>new Date(value).toLocaleString('ru-RU',{dateStyle:'short',timeStyle:'short'})

export function MeetingParticipants({meeting,visible,started,busy=false,onApprove,onAttendance,onAll,draft={}}:Props){
 const groups:{title:string;rows:ParticipantRow[]}[]=[
  {title:'Внутренние участники',rows:meeting.internal_participants.map(p=>({id:p.user_id,kind:'internal',name:p.last_name+' '+p.first_name,organizer:p.user_id===meeting.created_by,response:p.response,attended:p.attended,proposed_start_at:p.proposed_start_at,proposed_end_at:p.proposed_end_at}))},
  {title:'Заявители Helpdesk',rows:meeting.submitter_participants.map(p=>({id:p.submitter_id,kind:'submitter',name:p.last_name+' '+p.first_name,detail:p.department,organizer:p.submitter_id===meeting.created_by_submitter,response:p.response,attended:p.attended,proposed_start_at:p.proposed_start_at,proposed_end_at:p.proposed_end_at}))},
  {title:'Внешние участники',rows:meeting.external_participants.map(p=>({id:p.id,kind:'external',name:p.last_name+' '+p.first_name,detail:[p.company,visible?p.contact:''].filter(Boolean).join(' · '),organizer:false,attended:p.attended}))}
 ]
 const count=groups.reduce((sum,g)=>sum+g.rows.length,0)
 return <section className="meeting-participant-section meeting-attendance-section">
  <div className="meeting-outcome-heading"><h3>{started&&visible?'Участники и посещаемость':'Участники'} ({count})</h3>{onAll&&<button type="button" className="button secondary small" disabled={busy} onClick={onAll}>Все были</button>}</div>
  {groups.filter(g=>g.rows.length>0).map(g=><div className="meeting-attendance-group" key={g.title}><h4>{g.title}</h4>{g.rows.map(original=>{const p={...original,attended:draft[original.kind+':'+original.id]??original.attended};return <div className="meeting-attendance-person" key={p.id}>
   <div className="meeting-attendance-person-name"><b>{p.name}</b>{(p.organizer||p.detail)&&<small>{[p.organizer?'Организатор':'',p.detail].filter(Boolean).join(' · ')}</small>}{visible&&p.response==='time_proposed'&&p.proposed_start_at&&<small>Предлагает: {time(p.proposed_start_at)}{p.proposed_end_at?' — '+time(p.proposed_end_at):''}</small>}</div>
   {visible&&<span className={'meeting-response response-'+(p.response??'pending')}>{p.kind==='external'?'Внешний участник':p.response?responseLabels[p.response]:'—'}</span>}
   {visible&&started&&!onAttendance&&<span className={'meeting-attendance-state '+(p.attended===null?'is-empty':p.attended?'is-present':'is-absent')}>{p.attended===null?'Не отмечено':p.attended?'Был':'Не был'}</span>}
   {onApprove&&p.kind!=='external'&&p.response==='time_proposed'&&<button type="button" className="button secondary small" disabled={busy} onClick={()=>onApprove(p.kind as 'internal'|'submitter',p.id)}>Одобрить перенос</button>}
   {onAttendance&&<span className="meeting-attendance-control"><button type="button" className={p.attended===true?'button primary small':'button secondary small'} disabled={busy} onClick={()=>onAttendance(p.kind,p.id,true)}>Был</button><button type="button" className={p.attended===false?'button primary small':'button secondary small'} disabled={busy} onClick={()=>onAttendance(p.kind,p.id,false)}>Не был</button></span>}
  </div>})}</div>)}
 </section>
}
