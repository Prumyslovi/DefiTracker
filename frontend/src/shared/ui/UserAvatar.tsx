import type {User,Availability} from '../../types'
export const AVAILABILITY_LABELS:Record<Availability,string>={available:'Свободен',busy:'Занят',away:'Не на работе'}
export function UserAvatar({user,small=false}:{user?:Pick<User,'first_name'|'last_name'|'availability'|'avatar_path'>;small?:boolean}){
 const availability=user?.availability??'available'
 const name=user?[user.last_name,user.first_name].join(' '):'Неизвестный сотрудник'
 const path=user?.avatar_path
 return <span className={'avatar user-avatar'+(small?' small-avatar':'')} title={name+(user?' · '+AVAILABILITY_LABELS[availability]:'')}>
  {(path?.startsWith('data:image/jpeg;base64,')||path?.startsWith('data:image/png;base64,'))?<img src={path} alt=""/>:<span>{user?.last_name?.[0]??'?' }{user?.first_name?.[0]??''}</span>}
  {user&&<i aria-label={AVAILABILITY_LABELS[availability]} className={'avatar-availability '+availability}/>}
 </span>
}
