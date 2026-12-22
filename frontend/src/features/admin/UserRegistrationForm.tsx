import { useState, type FormEvent } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api'
import { PasswordInput } from '../../shared/ui/PasswordInput'

export function UserRegistrationForm(){
 const qc=useQueryClient()
 const [email,setEmail]=useState('');const [firstName,setFirstName]=useState('');const [lastName,setLastName]=useState('')
 const [password,setPassword]=useState('');const [confirmation,setConfirmation]=useState('');const [success,setSuccess]=useState('')
 const create=useMutation({mutationFn:()=>api.createUser({email:email.trim(),first_name:firstName.trim(),last_name:lastName.trim(),password}),onSuccess:()=>{setEmail('');setFirstName('');setLastName('');setPassword('');setConfirmation('');setSuccess('Учётная запись создана');qc.invalidateQueries({queryKey:['users']})}})
 function submit(e:FormEvent){e.preventDefault();setSuccess('');if(password!==confirmation)return;create.mutate()}
 return <section className="panel registration-panel"><div className="panel-heading"><div><h2>Создать учётную запись</h2><p className="muted">Регистрация доступна администратору. После создания пользователь сможет войти в систему.</p></div></div>
 <form className="registration-form" onSubmit={submit}>
  <label>Корпоративный email<input type="email" autoComplete="off" maxLength={254} required value={email} onChange={e=>setEmail(e.target.value)}/></label>
  <div className="registration-name-row"><label>Имя<input required maxLength={100} value={firstName} onChange={e=>setFirstName(e.target.value)}/></label><label>Фамилия<input required maxLength={100} value={lastName} onChange={e=>setLastName(e.target.value)}/></label></div>
  <div className="registration-name-row password-pair"><PasswordInput label="Пароль пользователя" value={password} onChange={setPassword} hint="Не менее 12 символов. Это постоянный пароль учётной записи."/><PasswordInput label="Повторите пароль" value={confirmation} onChange={setConfirmation}/></div>
  {password&&confirmation&&password!==confirmation&&<p className="form-error">Пароли не совпадают.</p>}{create.error&&<p className="form-error">{create.error.message}</p>}{success&&<p className="form-success">{success}</p>}
  <div className="registration-actions"><button className="button primary" disabled={create.isPending||!email.trim()||!firstName.trim()||!lastName.trim()||password.length<12||password!==confirmation}>{create.isPending?'Создаём…':'Создать пользователя'}</button></div>
 </form></section>
}
