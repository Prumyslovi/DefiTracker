import {useEffect,useMemo,useRef,useState} from 'react'
import {ChevronLeft,ChevronRight} from 'lucide-react'
import type {Meeting,MeetingPersonOption} from '../../types'
import {AppSelect} from '../../shared/ui/AppSelect'

type View='week'|'fortnight'|'month'
const HOUR_HEIGHT=56
const dayStart=(d:Date)=>new Date(d.getFullYear(),d.getMonth(),d.getDate())
const addDays=(d:Date,n:number)=>new Date(d.getFullYear(),d.getMonth(),d.getDate()+n)
const monday=(d:Date)=>addDays(dayStart(d),-(d.getDay()+6)%7)
const key=(d:Date)=>[d.getFullYear(),String(d.getMonth()+1).padStart(2,'0'),String(d.getDate()).padStart(2,'0')].join('-')
const time=(d:Date)=>d.toLocaleTimeString('ru-RU',{hour:'2-digit',minute:'2-digit'})
const overlapsDay=(m:Meeting,d:Date)=>new Date(m.starts_at)<addDays(d,1)&&new Date(m.ends_at)>d
const name=(m:Meeting)=>m.is_participant?m.title:'Встреча'
type Slot={meeting:Meeting;start:number;end:number;lane:number;lanes:number}
function daySlots(meetings:Meeting[],day:Date):Slot[]{
 const next=addDays(day,1)
 const items=meetings.filter(m=>overlapsDay(m,day)).map(meeting=>{
  const begin=new Date(meeting.starts_at),finish=new Date(meeting.ends_at)
  const start=begin<day?0:begin.getHours()*60+begin.getMinutes()
  const end=finish>=next?1440:finish.getHours()*60+finish.getMinutes()
  return {meeting,start,end:Math.max(start+1,end),lane:0,lanes:1}
 }).sort((a,b)=>a.start-b.start||a.end-b.end)
 // Группы пересекающихся интервалов получают общую ширину колонок.
 let group:Slot[]=[],groupEnd=0
 const flush=()=>{const count=Math.max(1,...group.map(s=>s.lane+1));group.forEach(s=>s.lanes=count);group=[]}
 for(const item of items){
  if(group.length&&item.start>=groupEnd)flush()
  const used=new Set(group.filter(other=>other.end>item.start).map(other=>other.lane))
  while(used.has(item.lane))item.lane++
  group.push(item);groupEnd=Math.max(groupEnd,item.end)
 }
 if(group.length)flush()
 return items
}

export function MeetingsCalendar({meetings,users,submitters,userId,selectedId,onSelect}:{meetings:Meeting[];users:MeetingPersonOption[];submitters:MeetingPersonOption[];userId:string;selectedId:string;onSelect:(id:string)=>void}){
 const [view,setView]=useState<View>('week')
 const [anchor,setAnchor]=useState(()=>dayStart(new Date()))
 const [person,setPerson]=useState('all')
 const [weekends,setWeekends]=useState(false)
 const scroll=useRef<HTMLDivElement>(null)
 useEffect(()=>{if(view!=='month'&&scroll.current)scroll.current.scrollTop=7*HOUR_HEIGHT},[view])
 const range=useMemo(()=>{
  if(view==='month'){const first=new Date(anchor.getFullYear(),anchor.getMonth(),1),start=monday(first),last=new Date(anchor.getFullYear(),anchor.getMonth()+1,0);const length=Math.ceil(((Date.UTC(last.getFullYear(),last.getMonth(),last.getDate())-Date.UTC(start.getFullYear(),start.getMonth(),start.getDate()))/86400000+1)/7)*7;return Array.from({length},(_,i)=>addDays(start,i))}
  const start=monday(anchor),days=view==='week'?7:14
  return Array.from({length:days},(_,i)=>addDays(start,i)).filter(d=>weekends||(d.getDay()!==0&&d.getDay()!==6))
 },[anchor,view,weekends])
 const filtered=useMemo(()=>meetings.filter(m=>person==='all'||(person.startsWith('u:')?m.internal_participants.some(p=>p.user_id===person.slice(2)):m.submitter_participants.some(p=>p.submitter_id===person.slice(2)))),[meetings,person])
 const changePeriod=(direction:number)=>setAnchor(current=>view==='month'?new Date(current.getFullYear(),current.getMonth()+direction,1):addDays(current,direction*(view==='week'?7:14)))
 const periodTitle=view==='month'?anchor.toLocaleDateString('ru-RU',{month:'long',year:'numeric'}):range.length?range[0].toLocaleDateString('ru-RU',{day:'numeric',month:'short'})+' — '+range[range.length-1].toLocaleDateString('ru-RU',{day:'numeric',month:'short',year:'numeric'}):''
 const eventButton=(meeting:Meeting,classes:string,style?:React.CSSProperties)=><button type="button" className={classes+(selectedId===meeting.id?' is-selected':'')+(meeting.status==='cancelled'?' is-cancelled':'')} key={meeting.id} style={style} onClick={()=>onSelect(meeting.id)} aria-pressed={selectedId===meeting.id} title={name(meeting)+' · '+time(new Date(meeting.starts_at))+' — '+time(new Date(meeting.ends_at))}><span>{time(new Date(meeting.starts_at))}–{time(new Date(meeting.ends_at))}</span><b>{name(meeting)}</b></button>
 return <section className="panel meetings-calendar" aria-label="Календарь встреч">
  <div className="meetings-calendar-toolbar"><div className="meetings-calendar-navigation"><button type="button" className="icon-btn" onClick={()=>changePeriod(-1)} aria-label="Предыдущий период"><ChevronLeft size={17}/></button><button type="button" className="button secondary small" onClick={()=>setAnchor(dayStart(new Date()))}>Сегодня</button><button type="button" className="icon-btn" onClick={()=>changePeriod(1)} aria-label="Следующий период"><ChevronRight size={17}/></button><strong>{periodTitle}</strong></div>
   <div className="meetings-calendar-controls"><label>Период<AppSelect aria-label="Период календаря встреч" value={view} onChange={event=>setView(event.target.value as View)}><option value="week">Неделя</option><option value="fortnight">Две недели</option><option value="month">Месяц</option></AppSelect></label><label>Участник<AppSelect aria-label="Участник календаря встреч" value={person} onChange={event=>setPerson(event.target.value)}><option value="all">Все участники</option><option value={'u:'+userId}>Мои встречи</option>{users.filter(p=>p.id!==userId).map(p=><option key={'u:'+p.id} value={'u:'+p.id}>{p.last_name} {p.first_name} · сотрудник</option>)}{submitters.map(p=><option key={'s:'+p.id} value={'s:'+p.id}>{p.last_name} {p.first_name} · Helpdesk</option>)}</AppSelect></label>{view!=='month'&&<label className="meeting-calendar-weekends"><input type="checkbox" checked={weekends} onChange={e=>setWeekends(e.target.checked)}/>Выходные</label>}</div>
  </div>
  <p className="meeting-calendar-scroll-hint">На узком экране календарь можно прокручивать по горизонтали.</p>
  {view==='month'?<div className="meeting-month-scroll"><div className="meeting-month-grid">{['Пн','Вт','Ср','Чт','Пт','Сб','Вс'].map(d=><div className="meeting-month-weekday" key={d}>{d}</div>)}{range.map(day=><div className={'meeting-month-day'+(day.getMonth()!==anchor.getMonth()?' is-outside':'')+(key(day)===key(new Date())?' is-today':'')} key={key(day)}><b>{day.getDate()}</b><div>{filtered.filter(m=>overlapsDay(m,day)).sort((a,b)=>a.starts_at.localeCompare(b.starts_at)).map(m=>eventButton(m,'meeting-month-event'))}</div></div>)}</div></div>:
  <div ref={scroll} className="meeting-hours-scroll"><div className="meeting-hours-grid" style={{gridTemplateColumns:'54px repeat('+range.length+',minmax(130px,1fr))'}}>
   <div className="meeting-hours-header meeting-hours-corner">Время</div>{range.map(day=><div key={key(day)} className={'meeting-hours-header'+(key(day)===key(new Date())?' is-today':'')}>{day.toLocaleDateString('ru-RU',{weekday:'short',day:'numeric',month:'short'})}</div>)}
   <div className="meeting-hour-labels">{Array.from({length:24},(_,h)=><div key={h} style={{height:HOUR_HEIGHT}}>{String(h).padStart(2,'0')}:00</div>)}</div>{range.map(day=><div className="meeting-hour-day" key={key(day)} style={{height:24*HOUR_HEIGHT}}>{daySlots(filtered,day).map(slot=>eventButton(slot.meeting,'meeting-hour-event',{top:(slot.start/60*HOUR_HEIGHT)+'px',height:Math.max(28,(slot.end-slot.start)/60*HOUR_HEIGHT)+'px',left:'calc('+((slot.lane/slot.lanes)*100)+'% + 2px)',width:'calc('+(100/slot.lanes)+'% - 4px)'}))}</div>)}
  </div></div>}
 </section>
}
