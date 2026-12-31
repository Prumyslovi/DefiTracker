import type {User,Availability} from '../../types'
import {useQuery} from '@tanstack/react-query'
import {useEffect,useState} from 'react'
import {api,getStoredUser} from '../../api'
export const AVAILABILITY_LABELS:Record<Availability,string>={available:'На месте',busy:'На встрече',away:'Не на работе'}
export function UserAvatar({user,small=false}:{user?:Pick<User,'first_name'|'last_name'|'availability'|'avatar_path'> & Partial<Pick<User,'id'>>;small?:boolean}){
 const [now,setNow]=useState(Date.now)
 const session=getStoredUser()
 const meetings=useQuery({queryKey:['meetings'],queryFn:api.meetings,enabled:Boolean(session&&user?.id),refetchInterval:60000})
 useEffect(()=>{const timer=window.setInterval(()=>setNow(Date.now()),30000);return()=>window.clearInterval(timer)},[])
 const inMeeting=Boolean(user?.id&&meetings.data?.items.some(meeting=>meeting.status==='scheduled'&&Date.parse(meeting.starts_at)<=now&&Date.parse(meeting.ends_at)>now&&meeting.internal_participants.some(person=>person.user_id===user.id&&person.response!=='not_attending')))
 const availability=user?.availability==='away'?'away':inMeeting?'busy':user?.availability??'available'
 const name=user?[user.last_name,user.first_name].join(' '):'Неизвестный сотрудник'
 const path=user?.avatar_path
 return <span className={'avatar user-avatar'+(small?' small-avatar':'')} title={name+(user?' · '+AVAILABILITY_LABELS[availability]:'')}>
  {(path?.startsWith('data:image/jpeg;base64,')||path?.startsWith('data:image/png;base64,'))?<img src={path} alt=""/>:<span>{user?.last_name?.[0]??'?' }{user?.first_name?.[0]??''}</span>}
  {user&&<i aria-label={AVAILABILITY_LABELS[availability]} className={'avatar-availability '+availability}/>}
 </span>
}
