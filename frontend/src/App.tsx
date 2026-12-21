import { useEffect, useState, type ComponentType } from 'react'
import { NavLink, Route, Routes, useNavigate } from 'react-router-dom'
import { Activity, Archive, Bell, BookOpen, ChevronDown, CircleUserRound, ClipboardList, LayoutDashboard, LogOut, Menu, Repeat, Settings, Shield, X, Search } from 'lucide-react'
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
import { TasksPage, TaskDialog, CreateTask } from './features/tasks/TasksPage'
import { DocumentationPage } from './features/docs/DocumentationPage'
import { GlobalSearch } from './features/search/GlobalSearch'


function App(){
 const [user,setUser]=useState<User|null>(getStoredUser()); const [mobileOpen,setMobileOpen]=useState(false)
 const [theme,setTheme]=useState<'graphite'|'light'|'ocean'|'forest'>(()=>{const value=localStorage.getItem('defitracker.theme');return value==='light'||value==='ocean'||value==='forest'?value:'graphite'})
 const [shortcutsEnabled,setShortcutsEnabled]=useState(()=>localStorage.getItem('defitracker.shortcuts.enabled')==='true')
 const [globalSearchOpen,setGlobalSearchOpen]=useState(false)
 const [selected,setSelected]=useState<Task|null>(null); const [createOpen,setCreateOpen]=useState(false)
 const [search,setSearch]=useState(''); const [filterStatus,setFilterStatus]=useState(''); const [filterPriority,setFilterPriority]=useState(''); const [filterAssignee,setFilterAssignee]=useState(''); const [filterCreator,setFilterCreator]=useState(''); const [createdFrom,setCreatedFrom]=useState(''); const [createdTo,setCreatedTo]=useState(''); const [overdueOnly,setOverdueOnly]=useState(false)
 const queryClient=useQueryClient(); const navigate=useNavigate()
 useEffect(()=>{document.documentElement.dataset.theme=theme;localStorage.setItem('defitracker.theme',theme)},[theme])
 useEffect(()=>{localStorage.setItem('defitracker.shortcuts.enabled',String(shortcutsEnabled))},[shortcutsEnabled])
 // Глобальные сочетания работают только после включения в настройках и вне полей ввода.
 useEffect(()=>{
  if(!user||!shortcutsEnabled)return
  const onGlobalShortcut=(event:KeyboardEvent)=>{
   const target=event.target as HTMLElement|null
   const typing=Boolean(target&&(target.isContentEditable||['INPUT','TEXTAREA','SELECT'].includes(target.tagName)))
   if(event.key==='Escape'&&globalSearchOpen){setGlobalSearchOpen(false);return}
   if(typing||event.altKey)return
   if(event.key==='?'&&!['/','/tasks'].includes(window.location.pathname)){event.preventDefault();navigate('/documentation');return}
   if((event.ctrlKey||event.metaKey)&&event.key.toLowerCase()==='k'){event.preventDefault();setGlobalSearchOpen(true);return}
   if(event.ctrlKey||event.metaKey)return
   if(event.key.toLowerCase()==='t'&&!document.querySelector('.task-dialog,.create-dialog,.global-search-dialog')){event.preventDefault();setCreateOpen(true)}
  }
  window.addEventListener('keydown',onGlobalShortcut)
  return()=>window.removeEventListener('keydown',onGlobalShortcut)
 },[user,shortcutsEnabled,globalSearchOpen,navigate])
 useEffect(()=>{if(!user&&sessionStorage.getItem('defitracker.refresh'))restoreRefreshToken().then(ok=>{if(ok)setUser(getStoredUser())})},[])
 const tasksQuery=useQuery({queryKey:['tasks',search,filterStatus,filterPriority,filterAssignee,filterCreator,createdFrom,createdTo,overdueOnly],queryFn:()=>{const p=new URLSearchParams();if(search.trim())p.set('search',search.trim());if(filterStatus)p.set('status',filterStatus);if(filterPriority)p.set('priority',filterPriority);if(filterAssignee)p.set('assigned_to',filterAssignee);if(filterCreator)p.set('created_by',filterCreator);if(createdFrom)p.set('created_from',createdFrom);if(createdTo)p.set('created_to',createdTo);if(overdueOnly)p.set('overdue_only','true');return fetchAllTasks(p)},enabled:!!user})
 const tasks=tasksQuery.data??[]
 const logout=async()=>{await api.logout();setUser(null);queryClient.clear();navigate('/')}
 const nav:Array<[string,string,ComponentType<{size?:number}>]>=[['/tasks','Задачи',ClipboardList],['/analytics','Аналитика',LayoutDashboard],['/reports','Отчёты',Activity],['/notifications','Уведомления',Bell],['/archive','Архив',Archive],['/recurring','Повторяющиеся',Repeat],['/settings','Настройки',Settings],['/documentation','Документация',BookOpen],...(user?.role==='admin'?[['/admin','Администрирование',Shield] as [string,string,ComponentType<{size?:number}>]]:[])]
 if(!user)return <Login onLogin={setUser}/>
 return <div className="app-shell"><aside className={mobileOpen?'sidebar mobile-sidebar open':'sidebar'}><div className="sidebar-brand"><span className="brand-mark">Д</span><span>ДефиТрекер</span><button className="mobile-close" onClick={()=>setMobileOpen(false)} aria-label="Закрыть меню"><X size={18}/></button></div><nav className="side-nav">{nav.map(([to,label,Icon])=><NavLink key={to} to={to} className={({isActive})=>isActive?'nav-link active':'nav-link'} onClick={()=>setMobileOpen(false)}><Icon size={17}/><span>{label}</span></NavLink>)}</nav><div className="sidebar-bottom"><button className="profile-link" onClick={()=>navigate('/profile')}><span className="avatar">{user.first_name?.[0]}{user.last_name?.[0]}</span><span className="profile-meta"><b>{user.first_name} {user.last_name}</b><small>{user.role==='admin'?'Администратор':'Пользователь'}</small></span><ChevronDown size={14}/></button><button className="nav-link" onClick={logout}><LogOut size={17}/><span>Выйти</span></button></div></aside>{mobileOpen&&<button className="mobile-backdrop" onClick={()=>setMobileOpen(false)} aria-label="Закрыть меню"/>}<div className="main-area"><header className="topbar"><button className="icon-btn mobile-menu" onClick={()=>setMobileOpen(true)} aria-label="Открыть меню"><Menu size={19}/></button><div className="topbar-context">Рабочее пространство <span>/</span> Команда</div><div className="topbar-actions"><button className="global-search-trigger" onClick={()=>setGlobalSearchOpen(true)} aria-label="Поиск по приложению"><Search size={16}/><span>Поиск</span>{shortcutsEnabled&&<kbd>Ctrl K</kbd>}</button><button className="icon-btn notification-shortcut" onClick={()=>navigate('/notifications')} aria-label="Уведомления"><Bell size={18}/></button><span className="topbar-user">{user.first_name} {user.last_name}</span><button className="icon-btn settings-shortcut" onClick={()=>navigate('/settings')} aria-label="Настройки"><Settings size={18}/></button><button className="icon-btn profile-shortcut" onClick={()=>navigate('/profile')} aria-label="Профиль"><CircleUserRound size={20}/></button></div></header><main className="page-content"><Routes>
 <Route path="/" element={<TasksPage tasks={tasks} loading={tasksQuery.isLoading} error={tasksQuery.error} onOpen={setSelected} onCreate={()=>setCreateOpen(true)} search={search} setSearch={setSearch} status={filterStatus} setStatus={setFilterStatus} priority={filterPriority} setPriority={setFilterPriority} assignee={filterAssignee} setAssignee={setFilterAssignee} creator={filterCreator} setCreator={setFilterCreator} createdFrom={createdFrom} setCreatedFrom={setCreatedFrom} createdTo={createdTo} setCreatedTo={setCreatedTo} overdueOnly={overdueOnly} setOverdueOnly={setOverdueOnly} userId={user.id} shortcutsEnabled={shortcutsEnabled}/>}/>
 <Route path="/tasks" element={<TasksPage tasks={tasks} loading={tasksQuery.isLoading} error={tasksQuery.error} onOpen={setSelected} onCreate={()=>setCreateOpen(true)} search={search} setSearch={setSearch} status={filterStatus} setStatus={setFilterStatus} priority={filterPriority} setPriority={setFilterPriority} assignee={filterAssignee} setAssignee={setFilterAssignee} creator={filterCreator} setCreator={setFilterCreator} createdFrom={createdFrom} setCreatedFrom={setCreatedFrom} createdTo={createdTo} setCreatedTo={setCreatedTo} overdueOnly={overdueOnly} setOverdueOnly={setOverdueOnly} userId={user.id} shortcutsEnabled={shortcutsEnabled}/>}/>
 <Route path="/analytics" element={<AnalyticsPage/>}/><Route path="/reports" element={<ReportsPage/>}/><Route path="/notifications" element={<NotificationsPage onOpenTask={async id=>{const t=await api.task(id);setSelected(t)}}/>}/><Route path="/archive" element={<ArchivePage onOpen={setSelected}/>}/><Route path="/recurring" element={<RecurringPage user={user}/>}/><Route path="/admin" element={user.role==='admin'?<AdminPage/>:<div className="empty-state">Недостаточно прав</div>}/><Route path="/profile" element={<ProfilePage user={user} onUpdated={setUser} onLogout={()=>{clearSession();queryClient.clear();setUser(null);navigate('/')}}/>}/><Route path="/settings" element={<SettingsPage theme={theme} onThemeChange={setTheme} shortcutsEnabled={shortcutsEnabled} onShortcutsChange={setShortcutsEnabled}/>}/><Route path="/documentation" element={<DocumentationPage/>}/><Route path="*" element={<div className="empty-state">Страница не найдена</div>}/>
 </Routes></main></div>{globalSearchOpen&&<GlobalSearch onClose={()=>setGlobalSearchOpen(false)} onOpenTask={async id=>{setGlobalSearchOpen(false);try{setSelected(await api.task(id))}catch{}}} onOpenRecurring={query=>{setGlobalSearchOpen(false);navigate('/recurring?search='+encodeURIComponent(query))}} onOpenPerson={id=>{setGlobalSearchOpen(false);setFilterAssignee(id);navigate('/tasks')}} onOpenNotifications={()=>{setGlobalSearchOpen(false);navigate('/notifications')}}/>}{selected&&<TaskDialog task={selected} user={user} shortcutsEnabled={shortcutsEnabled} onClose={()=>setSelected(null)} onChanged={()=>queryClient.invalidateQueries({queryKey:['tasks']})}/ >}{createOpen&&<CreateTask onClose={()=>setCreateOpen(false)} onCreated={()=>{setCreateOpen(false);queryClient.invalidateQueries({queryKey:['tasks']})}}/>}</div>
}











export default App
