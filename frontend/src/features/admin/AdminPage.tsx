import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { api } from '../../api'
import { PageHeading } from '../../shared/ui/PageHeading'

export function AdminPage(){
 const q=useQuery({queryKey:['users'],queryFn:api.users});const qc=useQueryClient()
 const [email,setEmail]=useState('');const [first,setFirst]=useState('');const [last,setLast]=useState('');const [password,setPassword]=useState('')
 const [resetTarget,setResetTarget]=useState('');const [resetPassword,setResetPassword]=useState('')
 const create=useMutation({mutationFn:()=>api.createUser({email,first_name:first,last_name:last,password}),onSuccess:()=>{setEmail('');setFirst('');setLast('');setPassword('');qc.invalidateQueries({queryKey:['users']})}})
 const access=useMutation({mutationFn:({id,input}:{id:string;input:unknown})=>api.updateAccess(id,input),onSuccess:()=>qc.invalidateQueries({queryKey:['users']})})
 const reset=useMutation({mutationFn:()=>api.resetPassword(resetTarget,resetPassword),onSuccess:()=>{setResetTarget('');setResetPassword('')}})
 return <div className="page-stack"><PageHeading title="Администрирование" subtitle="Управление учётными записями команды"/>
 <section className="panel"><h2>Создать пользователя</h2><form className="admin-create" onSubmit={e=>{e.preventDefault();create.mutate()}}><label>Email<input type="email" required value={email} onChange={e=>setEmail(e.target.value)}/></label><label>Имя<input required value={first} onChange={e=>setFirst(e.target.value)}/></label><label>Фамилия<input required value={last} onChange={e=>setLast(e.target.value)}/></label><label>Временный пароль<input type="password" minLength={12} required value={password} onChange={e=>setPassword(e.target.value)}/></label><button className="button primary" disabled={create.isPending}>Создать</button></form>{create.error&&<p className="form-error">{create.error.message}</p>}</section>
 <section className="panel"><div className="panel-heading"><h2>Пользователи</h2><span className="muted">{q.data?.items.length??0}</span></div>{q.data?.items.map(u=><div className="user-row admin-user-row" key={u.id}><span className="avatar">{u.first_name[0]}{u.last_name[0]}</span><div className="admin-user-identity"><b>{u.first_name} {u.last_name}</b><small>{u.email}</small></div><select aria-label={'Роль '+u.email} value={u.role} onChange={e=>access.mutate({id:u.id,input:{role:e.target.value}})}><option value="user">Пользователь</option><option value="admin">Администратор</option></select><label className="active-toggle"><input type="checkbox" checked={u.is_active} onChange={e=>access.mutate({id:u.id,input:{is_active:e.target.checked}})}/>Активен</label><button className="text-button" onClick={()=>{setResetTarget(u.id);setResetPassword('')}}>Сбросить пароль</button></div>)}</section>
 {resetTarget&&<section className="panel"><h2>Сброс пароля</h2><form className="admin-create" onSubmit={e=>{e.preventDefault();reset.mutate()}}><label>Новый временный пароль<input type="password" minLength={12} required value={resetPassword} onChange={e=>setResetPassword(e.target.value)}/></label><div className="dialog-footer"><button type="button" className="button secondary" onClick={()=>setResetTarget('')}>Отмена</button><button className="button primary" disabled={reset.isPending}>Сбросить и завершить сессии</button></div></form>{reset.error&&<p className="form-error">{reset.error.message}</p>}</section>}
 </div>
}
