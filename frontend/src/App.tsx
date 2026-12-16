import { useEffect, useState, type ComponentType, type FormEvent, type ReactNode } from 'react'
import { NavLink, Route, Routes, useNavigate } from 'react-router-dom'
import { Activity, Archive, Bell, ChevronDown, CircleUserRound, ClipboardList, LayoutDashboard, LogOut, Menu, Plus, Search, Shield, SunMoon, X } from 'lucide-react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, getStoredUser, restoreRefreshToken } from './api'
import { AnalyticsPage } from './features/analytics/AnalyticsPage'
import { ReportsPage } from './features/reports/ReportsPage'
import { NotificationsPage } from './features/notifications/NotificationsPage'
import type { Task, User } from './types'
import { Login } from './features/auth/LoginPage'
import { TasksPage, TaskDialog, CreateTask } from './features/tasks/TasksPage'


function App(){
 const [user,setUser]=useState<User|null>(getStoredUser()); const [mobileOpen,setMobileOpen]=useState(false)
 const [theme,setTheme]=useState<'dark'|'light'>(()=>(localStorage.getItem('defitracker.theme') as 'dark'|'light')||'dark')
 const [selected,setSelected]=useState<Task|null>(null); const [createOpen,setCreateOpen]=useState(false)
 const [search,setSearch]=useState(''); const [filterStatus,setFilterStatus]=useState(''); const [filterPriority,setFilterPriority]=useState('')
 const queryClient=useQueryClient(); const navigate=useNavigate()
 useEffect(()=>{document.documentElement.dataset.theme=theme;localStorage.setItem('defitracker.theme',theme)},[theme])
 useEffect(()=>{if(!user&&sessionStorage.getItem('defitracker.refresh'))restoreRefreshToken().then(ok=>{if(ok)setUser(getStoredUser())})},[])
 const tasksQuery=useQuery({queryKey:['tasks',search,filterStatus,filterPriority],queryFn:()=>{const p=new URLSearchParams({limit:'100'});if(search)p.set('search',search);if(filterStatus)p.set('status',filterStatus);if(filterPriority)p.set('priority',filterPriority);return api.tasks(p)},enabled:!!user})
 const tasks=tasksQuery.data?.items??[]
 const logout=async()=>{await api.logout();setUser(null);queryClient.clear();navigate('/')}
 const nav:Array<[string,string,ComponentType<{size?:number}>]>=[['/tasks','Задачи',ClipboardList],['/analytics','Аналитика',LayoutDashboard],['/reports','Отчёты',Activity],['/notifications','Уведомления',Bell],['/archive','Архив',Archive],...(user?.role==='admin'?[['/admin','Администрирование',Shield] as [string,string,ComponentType<{size?:number}>]]:[])]
 if(!user)return <Login onLogin={setUser}/>
 return <div className="app-shell"><aside className={mobileOpen?'sidebar mobile-sidebar open':'sidebar'}><div className="sidebar-brand"><span className="brand-mark">D</span><span>DefiTracker</span><button className="mobile-close" onClick={()=>setMobileOpen(false)} aria-label="Закрыть меню"><X size={18}/></button></div><nav className="side-nav">{nav.map(([to,label,Icon])=><NavLink key={to} to={to} className={({isActive})=>isActive?'nav-link active':'nav-link'} onClick={()=>setMobileOpen(false)}><Icon size={17}/><span>{label}</span></NavLink>)}</nav><div className="sidebar-bottom"><button className="nav-link" onClick={()=>setTheme(theme==='dark'?'light':'dark')}><SunMoon size={17}/><span>{theme==='dark'?'Светлая тема':'Тёмная тема'}</span></button><button className="profile-link" onClick={()=>navigate('/profile')}><span className="avatar">{user.first_name?.[0]}{user.last_name?.[0]}</span><span className="profile-meta"><b>{user.first_name} {user.last_name}</b><small>{user.role==='admin'?'Администратор':'Пользователь'}</small></span><ChevronDown size={14}/></button><button className="nav-link" onClick={logout}><LogOut size={17}/><span>Выйти</span></button></div></aside>{mobileOpen&&<button className="mobile-backdrop" onClick={()=>setMobileOpen(false)} aria-label="Закрыть меню"/>}<div className="main-area"><header className="topbar"><button className="icon-btn mobile-menu" onClick={()=>setMobileOpen(true)} aria-label="Открыть меню"><Menu size={19}/></button><div className="topbar-context">Рабочее пространство <span>/</span> Команда</div><div className="topbar-actions"><button className="icon-btn notification-shortcut" onClick={()=>navigate('/notifications')} aria-label="Уведомления"><Bell size={18}/></button><span className="topbar-user">{user.first_name} {user.last_name}</span><CircleUserRound size={20}/></div></header><main className="page-content"><Routes>
 <Route path="/" element={<TasksPage tasks={tasks} loading={tasksQuery.isLoading} error={tasksQuery.error} onOpen={setSelected} onCreate={()=>setCreateOpen(true)} search={search} setSearch={setSearch} status={filterStatus} setStatus={setFilterStatus} priority={filterPriority} setPriority={setFilterPriority}/>}/>
 <Route path="/tasks" element={<TasksPage tasks={tasks} loading={tasksQuery.isLoading} error={tasksQuery.error} onOpen={setSelected} onCreate={()=>setCreateOpen(true)} search={search} setSearch={setSearch} status={filterStatus} setStatus={setFilterStatus} priority={filterPriority} setPriority={setFilterPriority}/>}/>
 <Route path="/analytics" element={<AnalyticsPage/>}/><Route path="/reports" element={<ReportsPage/>}/><Route path="/notifications" element={<NotificationsPage onOpenTask={async id=>{const t=await api.task(id);setSelected(t)}}/>}/><Route path="/archive" element={<ArchivePage onOpen={setSelected}/>}/><Route path="/admin" element={user.role==='admin'?<AdminPage/>:<div className="empty-state">Недостаточно прав</div>}/><Route path="/profile" element={<ProfilePage user={user}/>}/><Route path="*" element={<div className="empty-state">Страница не найдена</div>}/>
 </Routes></main></div>{selected&&<TaskDialog task={selected} user={user} onClose={()=>setSelected(null)} onChanged={()=>queryClient.invalidateQueries({queryKey:['tasks']})}/ >}{createOpen&&<CreateTask onClose={()=>setCreateOpen(false)} onCreated={()=>{setCreateOpen(false);queryClient.invalidateQueries({queryKey:['tasks']})}}/>}</div>
}








function ArchivePage({onOpen}:{onOpen:(t:Task)=>void}){const q=useQuery({queryKey:['archive'],queryFn:()=>api.tasks(new URLSearchParams({limit:'100',include_archived:'true'}))});const items=q.data?.items.filter(t=>!!t.archived_at)??[];return <div className="page-stack"><PageHeading title="Архив" subtitle="Архивные задачи не отображаются на общей доске"/><section className="panel">{items.map(t=><button className="user-row archive-row" key={t.id} onClick={()=>onOpen(t)}><Archive size={16}/><div><b>{t.title}</b><small>{t.id.slice(0,8)} · {STATUS_LABELS[t.status]}</small></div></button>)}</section></div>}
function AdminPage(){const q=useQuery({queryKey:['users'],queryFn:api.users});const qc=useQueryClient();const [email,setEmail]=useState('');const [first,setFirst]=useState('');const [last,setLast]=useState('');const [password,setPassword]=useState('');const create=useMutation({mutationFn:()=>api.createUser({email,first_name:first,last_name:last,password}),onSuccess:()=>{setEmail('');setFirst('');setLast('');setPassword('');qc.invalidateQueries({queryKey:['users']})}});return <div className="page-stack"><PageHeading title="Администрирование" subtitle="Управление учётными записями команды"/><section className="panel"><h2>Создать пользователя</h2><form className="admin-create" onSubmit={e=>{e.preventDefault();create.mutate()}}><label>Email<input type="email" required value={email} onChange={e=>setEmail(e.target.value)}/></label><label>Имя<input required value={first} onChange={e=>setFirst(e.target.value)}/></label><label>Фамилия<input required value={last} onChange={e=>setLast(e.target.value)}/></label><label>Временный пароль<input type="password" minLength={12} required value={password} onChange={e=>setPassword(e.target.value)}/></label><button className="button primary">Создать</button></form>{create.error&&<p className="form-error">{create.error.message}</p>}</section><section className="panel">{q.data?.items.map(u=><div className="user-row" key={u.id}><span className="avatar">{u.first_name[0]}{u.last_name[0]}</span><div><b>{u.first_name} {u.last_name}</b><small>{u.email}</small></div><span className="role-pill">{u.role}</span><span className="muted">{u.is_active?'Активен':'Заблокирован'}</span></div>)}</section></div>}
function ProfilePage({user}:{user:User}){return <div className="page-stack"><PageHeading title="Профиль" subtitle="Учётная запись"/><section className="panel profile-panel"><h2>{user.first_name} {user.last_name}</h2><p>{user.email}</p><p className="muted">{user.role==='admin'?'Администратор':'Пользователь'}</p><p className="muted">Редактирование профиля и смена пароля будут подключены к соответствующим endpoints в следующем API проходе.</p></section></div>}
export default App
