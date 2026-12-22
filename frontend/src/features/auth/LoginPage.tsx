import { useState, type FormEvent } from 'react'
import { api, setSession } from '../../api'
import { PasswordInput } from '../../shared/ui/PasswordInput'
import type { User } from '../../types'

export function Login({onLogin}:{onLogin:(u:User)=>void}) {
  const [email,setEmail]=useState(''); const [password,setPassword]=useState(''); const [session,setSessionID]=useState('')
  const [error,setError]=useState(''); const [busy,setBusy]=useState(false)
  async function submit(e:FormEvent){e.preventDefault();setError('');setBusy(true)
    try {let sid=session;if(!sid){const s=await api.createLoginSession(email);sid=s.session_id;setSessionID(sid)}
      const tokens=await api.login(sid,password);setSession(tokens);onLogin(tokens.user)
    } catch(err){setError(err instanceof Error?err.message:'Не удалось войти')} finally{setBusy(false)}
  }
  return <main className="login-screen"><form className="login-card" onSubmit={submit}><div className="login-brand"><span className="brand-mark">D</span>DefiTracker</div><h1>Вход в систему</h1><p className="muted">Используйте корпоративную учётную запись</p><label>Email<input type="email" autoComplete="username" required value={email} onChange={e=>{setEmail(e.target.value);setSessionID('')}} /></label><PasswordInput label="Пароль" autoComplete="current-password" value={password} onChange={setPassword}/>{error&&<p className="form-error">{error}</p>}<button className="button primary login-submit" disabled={busy}>{busy?'Входим…':'Войти'}</button><small>Доступ выдаёт администратор системы</small></form></main>
}
