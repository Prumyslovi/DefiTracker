import type { User } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'

export function ProfilePage({user}:{user:User}){return <div className="page-stack"><PageHeading title="Профиль" subtitle="Учётная запись"/><section className="panel profile-panel"><h2>{user.first_name} {user.last_name}</h2><p>{user.email}</p><p className="muted">{user.role==='admin'?'Администратор':'Пользователь'}</p><p className="muted">Редактирование профиля и смена пароля будут подключены к соответствующим endpoints в следующем API проходе.</p></section></div>}
