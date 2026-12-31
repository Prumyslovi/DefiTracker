import {AppSelect} from '../../shared/ui/AppSelect'
import { useState, type FormEvent } from 'react'
import { useMutation,useQueryClient } from '@tanstack/react-query'
import { api, updateStoredUser } from '../../api'
import type { User,Availability } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'
import { PasswordInput } from '../../shared/ui/PasswordInput'
import {UserAvatar,AVAILABILITY_LABELS} from '../../shared/ui/UserAvatar'

export function ProfilePage({user,onUpdated,onLogout}:{user:User;onUpdated:(u:User)=>void;onLogout:()=>void}) {
 const [email,setEmail]=useState(user.email);const [firstName,setFirstName]=useState(user.first_name);const [lastName,setLastName]=useState(user.last_name)
 const [currentPassword,setCurrentPassword]=useState('');const [newPassword,setNewPassword]=useState('');const [confirmation,setConfirmation]=useState('')
 const [profileMessage,setProfileMessage]=useState('')
 const qc=useQueryClient()
 const [availability,setAvailability]=useState<Availability>(user.availability??'available')
 const [avatar,setAvatar]=useState<string|undefined>()
 const [avatarError,setAvatarError]=useState('')
 function selectAvatar(file?:File){
  if(!file)return
  if(!['image/jpeg','image/png'].includes(file.type)||file.size>5*1024*1024){setAvatarError('Выберите PNG или JPEG размером до 5 МБ.');return}
  const reader=new FileReader()
  reader.onload=()=>{setAvatar(String(reader.result));setAvatarError('')}
  reader.onerror=()=>setAvatarError('Не удалось прочитать изображение.')
  reader.readAsDataURL(file)
 }
 const save=useMutation({mutationFn:()=>api.updateOwnProfile({email:email.trim(),first_name:firstName.trim(),last_name:lastName.trim(),availability,...(avatar!==undefined?{avatar}:{})}),onSuccess:u=>{updateStoredUser(u);onUpdated(u);setAvatar(undefined);qc.invalidateQueries({queryKey:['directory']});qc.invalidateQueries({queryKey:['users']});setProfileMessage('Изменения сохранены')}})
 const change=useMutation({mutationFn:()=>api.changeOwnPassword(currentPassword,newPassword),onSuccess:()=>{api.logout().finally(onLogout)}})
 function submitProfile(e:FormEvent){e.preventDefault();setProfileMessage('');save.mutate()}
 function submitPassword(e:FormEvent){e.preventDefault();change.mutate()}
 const dirty=email.trim()!==user.email||firstName.trim()!==user.first_name||lastName.trim()!==user.last_name||availability!==(user.availability??'available')||avatar!==undefined
 return <div className="page-stack"><PageHeading title="Профиль" subtitle="Личные данные и параметры безопасности"/>
 <section className="panel profile-panel"><div className="panel-heading"><div><h2>Личные данные</h2><p className="muted">Информация, отображаемая в рабочем пространстве.</p></div></div>
 <form className="profile-form" onSubmit={submitProfile}><div className="profile-avatar-row"><UserAvatar user={{...user,availability,avatar_path:avatar??user.avatar_path}}/><div><label className="button secondary profile-avatar-upload">Загрузить аватар<input type="file" accept="image/png,image/jpeg" onChange={event=>{selectAvatar(event.target.files?.[0]);event.target.value=''}}/></label>{(avatar??user.avatar_path)&&<button type="button" className="text-button" onClick={()=>setAvatar('')}>Удалить аватар</button>}<small className="muted">PNG или JPEG, до 5 МБ</small></div></div>{avatarError&&<p className="form-error">{avatarError}</p>}<label>Статус сотрудника<AppSelect value={availability} onChange={event=>setAvailability(event.target.value as Availability)}>{Object.entries(AVAILABILITY_LABELS).map(([v,label])=><option key={v} value={v}>{label}</option>)}</AppSelect></label><label>Email<input type="email" autoComplete="email" maxLength={254} required value={email} onChange={e=>setEmail(e.target.value)}/></label><div className="registration-name-row"><label>Имя<input required maxLength={100} value={firstName} onChange={e=>setFirstName(e.target.value)}/></label><label>Фамилия<input required maxLength={100} value={lastName} onChange={e=>setLastName(e.target.value)}/></label></div><div className="profile-meta-line"><span>Роль</span><b>{user.role==='admin'?'Администратор':'Пользователь'}</b></div>{save.error&&<p className="form-error">{save.error.message}</p>}{profileMessage&&<p className="form-success">{profileMessage}</p>}<div className="profile-actions"><button className="button primary" disabled={!dirty||save.isPending}>{save.isPending?'Сохраняем…':'Сохранить изменения'}</button></div></form></section>
 <section className="panel profile-panel"><div className="panel-heading"><div><h2>Смена пароля</h2><p className="muted">После смены пароля текущая сессия завершится. Войдите с новым паролем.</p></div></div>
 <form className="profile-form" onSubmit={submitPassword}><PasswordInput label="Текущий пароль" autoComplete="current-password" value={currentPassword} onChange={setCurrentPassword}/><div className="registration-name-row password-pair"><PasswordInput label="Новый пароль" value={newPassword} onChange={setNewPassword} hint="Минимум 12 символов."/><PasswordInput label="Повторите новый пароль" value={confirmation} onChange={setConfirmation}/></div>{newPassword&&confirmation&&newPassword!==confirmation&&<p className="form-error">Новые пароли не совпадают.</p>}{change.error&&<p className="form-error">{change.error.message}</p>}<div className="profile-actions"><button className="button primary" disabled={change.isPending||newPassword.length<12||newPassword!==confirmation||newPassword===currentPassword}>{change.isPending?'Изменяем…':'Изменить пароль'}</button></div></form></section></div>
}
