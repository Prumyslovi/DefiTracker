import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api'
import { PageHeading } from '../../shared/ui/PageHeading'
import { UserRegistrationForm } from './UserRegistrationForm'

export function AdminPage(){
 const q=useQuery({queryKey:['users'],queryFn:api.users});const qc=useQueryClient()
 const [resetTarget,setResetTarget]=useState('');const [resetPassword,setResetPassword]=useState('')
 const access=useMutation({mutationFn:({id,input}:{id:string;input:unknown})=>api.updateAccess(id,input),onSuccess:()=>qc.invalidateQueries({queryKey:['users']})})
 const reset=useMutation({mutationFn:()=>api.resetPassword(resetTarget,resetPassword),onSuccess:()=>{setResetTarget('');setResetPassword('')}})
 return <div className="page-stack"><PageHeading title="Администрирование" subtitle="Управление учётными записями команды"/>
 <UserRegistrationForm/>
 <section className="panel"><div className="panel-heading"><h2>Пользователи</h2><span className="muted">{q.data?.items.length??0}</span></div>{q.isLoading?<p className="muted">Загрузка пользователей…</p>:q.error?<p className="form-error">{q.error.message}</p>:q.data?.items.map(u=><div className="user-row admin-user-row" key={u.id}><span className="avatar">{u.first_name[0]}{u.last_name[0]}</span><div className="admin-user-identity"><b>{u.first_name} {u.last_name}</b><small>{u.email}</small></div><select aria-label={'Роль '+u.email} value={u.role} onChange={e=>access.mutate({id:u.id,input:{role:e.target.value}})}><option value="user">Пользователь</option><option value="admin">Администратор</option></select><label className="active-toggle"><input type="checkbox" checked={u.is_active} onChange={e=>access.mutate({id:u.id,input:{is_active:e.target.checked}})}/>Активен</label><button className="text-button" onClick={()=>{setResetTarget(u.id);setResetPassword('')}}>Сбросить пароль</button></div>)}</section>
 {resetTarget&&<section className="panel"><h2>Сброс пароля</h2><form className="admin-create" onSubmit={e=>{e.preventDefault();reset.mutate()}}><label>Новый пароль<input type="password" autoComplete="new-password" minLength={12} maxLength={128} required value={resetPassword} onChange={e=>setResetPassword(e.target.value)}/></label><small className="muted">Это новый пароль учётной записи. Система не требует его автоматической смены при первом входе.</small><div className="dialog-footer"><button type="button" className="button secondary" onClick={()=>setResetTarget('')}>Отмена</button><button className="button primary" disabled={reset.isPending||resetPassword.length<12}>Сбросить пароль</button></div></form>{reset.error&&<p className="form-error">{reset.error.message}</p>}</section>}
 </div>
}
