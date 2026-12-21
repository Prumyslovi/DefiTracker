import { useEffect, useState, type ComponentType } from 'react'
import { NavLink, Route, Routes, useNavigate } from 'react-router-dom'
import { Activity, Archive, Bell, BookOpen, ChevronDown, CircleUserRound, ClipboardList, LayoutDashboard, LogOut, Menu, Repeat, Settings, Shield, X } from 'lucide-react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { api, clearSession, fetchAllTasks, getStoredUser, restoreRefreshToken } from './api'
import { AnalyticsPage } from './features/analytics/AnalyticsPage'
import { ReportsPage } from './features/reports/ReportsPage'
import { NotificationsPage } from './features/notifications/NotificationsPage'
import { ArchivePage } from './features/archive/ArchivePage'
import { AdminPage } from './features/admin/AdminPage'
import { ProfilePage } from './features/profile/ProfilePage'
import { SettingsPage } from './features/settings/SettingsPage'
import { RecurringPage } from './features/recurring/RecurringPage'
import type { Task, User } from './types'
import { Login } from './features/auth/LoginPage'
import { TasksPage, TaskDialog, CreateTask } from './features/tasks/TasksPage'\nimport { DocumentationPage } from './features/docs/DocumentationPage'


function App(){
 const [user,setUser]=useState<User|null>(getStoredUser()); const [mobileOpen,setMobileOpen]=useState(false)
 const [theme,setTheme]=useState<'dark'|'light'>(()=>localStorage.getItem('defitracker.theme')==='light'?'light':'dark')
 const [selected,setSelected]=useState<Task|null>(null); const [createOpen,setCreateOpen]=useState(false)
 const [search,setSearch]=useState(''); const [filterStatus,setFilterStatus]=useState(''); const [filterPriority,setFilterPriority]=useState(''); const [filterAssignee,setFilterAssignee]=useState(''); const [filterCreator,setFilterCreator]=useState(''); const [createdFrom,setCreatedFrom]=useState(''); const [createdTo,setCreatedTo]=useState(''); const [overdueOnly,setOverdueOnly]=useState(false)
 const queryClient=useQueryClient(); const navigate=useNavigate()
 useEffect(()=>{document.documentElement.dataset.theme=theme;localStorage.setItem('defitracker.theme',theme)},[theme])
 useEffect(()=>{if(!user&&sessionStorage.getItem('defitracker.refresh'))restoreRefreshToken().then(ok=>{if(ok)setUser(getStoredUser())})},[])
 const tasksQuery=useQuery({queryKey:['tasks',search,filterStatus,filterPriority,filterAssignee,filterCreator,createdFrom,createdTo,overdueOnly],queryFn:()=>{const p=new URLSearchParams();if(search.trim())p.set('search',search.trim());if(filterStatus)p.set('status',filterStatus);if(filterPriority)p.set('priority',filterPriority);if(filterAssignee)p.set('assigned_to',filterAssignee);if(filterCreator)p.set('created_by',filterCreator);if(createdFrom)p.set('created_from',createdFrom);if(createdTo)p.set('created_to',createdTo);if(overdueOnly)p.set('overdue_only','true');return fetchAllTasks(p)},enabled:!!user})
 const tasks=tasksQuery.data??[]
 const logout=async()=>{await api.logout();setUser(null);queryClient.clear();navigate('/')}
 const nav:Array<[string,string,ComponentType<{size?:number}>]>=[['/tasks','Задачи',ClipboardList],['/analytics','Аналитика',LayoutDashboard],['/reports','Отчёты',Activity],['/notifications','Уведомления',Bell],['/archive','Архив',Archive],['/recurring','Повторяющиеся',Repeat],['/settings','Настройки',Settings],['/documentation','Документация',BookOpen],...(user?.role==='admin'?[['/admin','Администрирование',Shield] as [string,string,ComponentType<{size?:number}>]]:[])]
 if(!user)return <Login onLogin={setUser}/>
 return <div className="app-shell"><aside className={mobileOpen?'sidebar mobile-sidebar open':'sidebar'}><div className="sidebar-brand"><span className="brand-mark">Д</span><span>ДефиТрекер</span><button className="mobile-close" onClick={()=>setMobileOpen(false)} aria-label="Закрыть меню"><X size={18}/></button></div><nav className="side-nav">{nav.map(([to,label,Icon])=><NavLink key={to} to={to} className={({isActive})=>isActive?'nav-link active':'nav-link'} onClick={()=>setMobileOpen(false)}><Icon size={17}/><span>{label}</span></NavLink>)}</nav><div className="sidebar-bottom"><button className="profile-link" onClick={()=>navigate('/profile')}><span className="avatar">{user.first_name?.[0]}{user.last_name?.[0]}</span><span className="profile-meta"><b>{user.first_name} {user.last_name}</b><small>{user.role==='admin'?'Администратор':'Пользователь'}</small></span><ChevronDown size={14}/></button><button className="nav-link" onClick={logout}><LogOut size={17}/><span>Выйти</span></button></div></aside>{mobileOpen&&<button className="mobile-backdrop" onClick={()=>setMobileOpen(false)} aria-label="Закрыть меню"/>}<div className="main-area"><header className="topbar"><button className="icon-btn mobile-menu" onClick={()=>setMobileOpen(true)} aria-label="Открыть меню"><Menu size={19}/></button><div className="topbar-context">Рабочее пространство <span>/</span> Команда</div><div className="topbar-actions"><button className="icon-btn notification-shortcut" onClick={()=>navigate('/notifications')} aria-label="Уведомления"><Bell size={18}/></button><span className="topbar-user">{user.first_name} {user.last_name}</span><button className="icon-btn settings-shortcut" onClick={()=>navigate('/settings')} aria-label="Настройки"><Settings size={18}/></button><button className="icon-btn profile-shortcut" onClick={()=>navigate('/profile')} aria-label="Профиль"><CircleUserRound size={20}/></button></div></header><main className="page-content"><Routes>
 <Route path="/" element={<TasksPage tasks={tasks} loading={tasksQuery.isLoading} error={tasksQuery.error} onOpen={setSelected} onCreate={()=>setCreateOpen(true)} search={search} setSearch={setSearch} status={filterStatus} setStatus={setFilterStatus} priority={filterPriority} setPriority={setFilterPriority} assignee={filterAssignee} setAssignee={setFilterAssignee} creator={filterCreator} setCreator={setFilterCreator} createdFrom={createdFrom} setCreatedFrom={setCreatedFrom} createdTo={createdTo} setCreatedTo={setCreatedTo} overdueOnly={overdueOnly} setOverdueOnly={setOverdueOnly} userId={user.id}/>}/>
 <Route path="/tasks" element={<TasksPage tasks={tasks} loading={tasksQuery.isLoading} error={tasksQuery.error} onOpen={setSelected} onCreate={()=>setCreateOpen(true)} search={search} setSearch={setSearch} status={filterStatus} setStatus={setFilterStatus} priority={filterPriority} setPriority={setFilterPriority} assignee={filterAssignee} setAssignee={setFilterAssignee} creator={filterCreator} setCreator={setFilterCreator} createdFrom={createdFrom} setCreatedFrom={setCreatedFrom} createdTo={createdTo} setCreatedTo={setCreatedTo} overdueOnly={overdueOnly} setOverdueOnly={setOverdueOnly} userId={user.id}/>}/>
 <Route path="/analytics" element={<AnalyticsPage/>}/><Route path="/reports" element={<ReportsPage/>}/><Route path="/notifications" element={<NotificationsPage onOpenTask={async id=>{const t=await api.task(id);setSelected(t)}}/>}/><Route path="/archive" element={<ArchivePage onOpen={setSelected}/>}/><Route path="/recurring" element={<RecurringPage user={user}/>}/><Route path="/admin" element={user.role==='admin'?<AdminPage/>:<div className="empty-state">Недостаточно прав</div>}/><Route path="/profile" element={<ProfilePage user={user} onUpdated={setUser} onLogout={()=>{clearSession();queryClient.clear();setUser(null);navigate('/')}}/>}/><Route path="/settings" element={<SettingsPage theme={theme} onThemeChange={setTheme}/>}/><Route path="/documentation" element={<DocumentationPage/>}/><Route path="*" element={<div className="empty-state">Страница не найдена</div>}/>
 </Routes></main></div>{selected&&<TaskDialog task={selected} user={user} onClose={()=>setSelected(null)} onChanged={()=>queryClient.invalidateQueries({queryKey:['tasks']})}/ >}{createOpen&&<CreateTask onClose={()=>setCreateOpen(false)} onCreated={()=>{setCreateOpen(false);queryClient.invalidateQueries({queryKey:['tasks']})}}/>}</div>
}











export default App
