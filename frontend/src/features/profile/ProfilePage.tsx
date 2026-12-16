import { useState, type FormEvent } from 'react'
import { useMutation } from '@tanstack/react-query'
import { api } from '../../api'
import type { User } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'

export function ProfilePage({user,onUpdated,onLogout}:{user:User;onUpdated:(u:User)=>void;onLogout:()=>void}) {
 const [email,setEmail]=useState(user.email);const [first,setFirst]=useState(user.first_name);const [last,setLast]=useState(user.last_name)
 const [currentPassword,setCurrentPassword]=useState('');const [newPassword,setNewPassword]=useState('')
 const [message,setMessage]=useState('')
 const save=useMutation({mutationFn:()=>api.updateOwnProfile({email,first_name:first,last_name:last}),onSuccess:u=>{onUpdated(u);setMessage('Профиль обновлён')}})
 const change=useMutation({mutationFn:()=>api.changeOwnPassword(currentPassword,newPassword),onSuccess:()=>{setMessage('Пароль изменён. Выполните вход с новым паролем.');onLogout()}})
 return <div className="page-stack"><PageHeading title="Профиль" subtitle="Личные данные и безопасность учётной записи"/>
 <section className="panel profile-panel"><h2>Личные данные</h2><form className="admin-create" onSubmit={(e:FormEvent)=>{e.preventDefault();save.mutate()}}><label>Email<input type="email" required value={email} onChange={e=>setEmail(e.target.value)}/></label><label>Имя<input required maxLength={100} value={first} onChange={e=>setFirst(e.target.value)}/></label><label>Фамилия<input required maxLength={100} value={last} onChange={e=>setLast(e.target.value)}/></label><button className="button primary" disabled={save.isPending}>Сохранить</button></form>{save.error&&<p className="form-error">{save.error.message}</p>}</section>
 <section className="panel profile-panel"><h2>Смена пароля</h2><form className="admin-create" onSubmit={(e:FormEvent)=>{e.preventDefault();change.mutate()}}><label>Текущий пароль<input type="password" autoComplete="current-password" required value={currentPassword} onChange={e=>setCurrentPassword(e.target.value)}/></label><label>Новый пароль<input type="password" autoComplete="new-password" minLength={12} maxLength={128} required value={newPassword} onChange={e=>setNewPassword(e.target.value)}/></label><button className="button primary" disabled={change.isPending}>Изменить пароль</button></form>{change.error&&<p className="form-error">{change.error.message}</p>}</section>{message&&<p className="muted">{message}</p>}</div>
}
