import { useEffect, useRef, useState, type ComponentType } from 'react'
import { NavLink, Route, Routes, useNavigate } from 'react-router-dom'
import { Activity, Archive, Bell, BookOpen, ChevronDown, CircleUserRound, ClipboardList, LayoutDashboard, LogOut, Menu, Repeat, Settings, Shield, X, Search, PanelLeftClose, PanelLeftOpen } from 'lucide-react'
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
 const [user,setUser]=useState<User|null>(getStoredUser()); const [mobileOpen,setMobileOpen]=useState(false); const [sidebarCollapsed,setSidebarCollapsed]=useState(()=>localStorage.getItem('defitracker.sidebar.collapsed')==='true'); const [notificationToast,setNotificationToast]=useState(false); const [appToast,setAppToast]=useState(''); const previousUnread=useRef<number|null>(null)
 const [theme,setTheme]=useState<'graphite'|'light'|'ocean'|'forest'|'creme'|'telegram'>(()=>{const value=localStorage.getItem('defitracker.theme');return value==='light'||value==='ocean'||value==='forest'||value==='creme'||value==='telegram'?value:'graphite'})
 const [shortcutsEnabled,setShortcutsEnabled]=useState(()=>localStorage.getItem('defitracker.shortcuts.enabled')==='true')
 const [globalSearchOpen,setGlobalSearchOpen]=useState(false)
 const [selected,setSelected]=useState<Task|null>(null); const [createOpen,setCreateOpen]=useState(false); const [createInitialStatus,setCreateInitialStatus]=useState<import('./types').TaskStatus>('planned')
 const [search,setSearch]=useState(''); const [filterStatus,setFilterStatus]=useState(''); const [filterPriority,setFilterPriority]=useState(''); const [filterAssignee,setFilterAssignee]=useState(''); const [filterCreator,setFilterCreator]=useState(''); const [createdFrom,setCreatedFrom]=useState(''); const [createdTo,setCreatedTo]=useState(''); const [overdueOnly,setOverdueOnly]=useState(false)
 const queryClient=useQueryClient(); const navigate=useNavigate(); const notificationsQuery=useQuery({queryKey:['notifications'],queryFn:()=>api.notifications(),enabled:!!user,refetchInterval:30000,refetchOnWindowFocus:true}); const unreadCount=notificationsQuery.data?.unread_count??0; const recurringCountQuery=useQuery({queryKey:['recurring'],queryFn:api.recurring,enabled:!!user,refetchInterval:60000}); const recurringCount=recurringCountQuery.data?.items.length??0
 useEffect(()=>{const onToast=(event:Event)=>{const custom=event as CustomEvent<{message?:string}>;setAppToast(custom.detail?.message||'Не удалось выполнить действие.');};window.addEventListener('defitracker:toast',onToast);return()=>window.removeEventListener('defitracker:toast',onToast)},[])
 useEffect(()=>{if(!appToast)return;const timer=window.setTimeout(()=>setAppToast(''),4500);return()=>window.clearTimeout(timer)},[appToast])
 useEffect(()=>{document.documentElement.dataset.theme=theme;localStorage.setItem('defitracker.theme',theme)},[theme])
 useEffect(()=>{const root=document.documentElement;const fontSize=Number(localStorage.getItem('defitracker.font-size')||'14');root.style.setProperty('--ui-font-scale',String((fontSize>=14&&fontSize<=20?fontSize:14)/14));try{const sizes=JSON.parse(localStorage.getItem('defitracker.heading-sizes')||'{}');root.style.setProperty('--heading-page-size',(Number(sizes.page)||20)+'px');root.style.setProperty('--heading-section-size',(Number(sizes.section)||18)+'px');root.style.setProperty('--heading-card-size',(Number(sizes.card)||16)+'px')}catch{root.style.setProperty('--heading-page-size','20px');root.style.setProperty('--heading-section-size','18px');root.style.setProperty('--heading-card-size','16px')}},[])
 useEffect(()=>{localStorage.setItem('defitracker.sidebar.collapsed',String(sidebarCollapsed))},[sidebarCollapsed])
 useEffect(()=>{const previous=previousUnread.current;previousUnread.current=unreadCount;if(previous!==null&&unreadCount>previous){setNotificationToast(true);const timer=window.setTimeout(()=>setNotificationToast(false),5000);return()=>window.clearTimeout(timer)}},[unreadCount])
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
 const tasksQuery=useQuery({queryKey:['tasks',search,filterStatus,filterPriority,filterAssignee,filterCreator,createdFrom,createdTo,overdueOnly],queryFn:()=>{const p=new URLSearchParams();p.set('type','standard');if(search.trim())p.set('search',search.trim());if(filterStatus)p.set('status',filterStatus);if(filterPriority)p.set('priority',filterPriority);if(filterAssignee)p.set('assigned_to',filterAssignee);if(filterCreator)p.set('created_by',filterCreator);if(createdFrom)p.set('created_from',createdFrom);if(createdTo)p.set('created_to',createdTo);if(overdueOnly)p.set('overdue_only','true');return fetchAllTasks(p)},enabled:!!user})
 const tasks=tasksQuery.data??[]
 const logout=async()=>{await api.logout();setUser(null);queryClient.clear();navigate('/')}
 const nav:Array<[string,string,ComponentType<{size?:number}>]>=[['/tasks','Задачи',ClipboardList],['/analytics','Аналитика',LayoutDashboard],['/reports','Отчёты',Activity],['/notifications','Уведомления',Bell],['/archive','Архив',Archive],['/recurring','Повторяющиеся',Repeat],['/settings','Настройки',Settings],['/documentation','Документация',BookOpen],...(user?.role==='admin'?[['/admin','Администрирование',Shield] as [string,string,ComponentType<{size?:number}>]]:[])]
 if(!user)return <Login onLogin={setUser}/>
 return <div className="app-shell"><aside className={(mobileOpen?'sidebar mobile-sidebar open':'sidebar')+(sidebarCollapsed?' collapsed':'')}><div className="sidebar-brand"><span className="brand-mark">Д</span><span className="sidebar-brand-title">ДефиТрекер</span><button className="sidebar-collapse-toggle" type="button" onClick={()=>setSidebarCollapsed(v=>!v)} aria-label={sidebarCollapsed?'Развернуть меню':'Свернуть меню'} title={sidebarCollapsed?'Развернуть меню':'Свернуть меню'}>{sidebarCollapsed?<PanelLeftOpen size={17}/>:<PanelLeftClose size={17}/>}</button><button className="mobile-close" onClick={()=>setMobileOpen(false)} aria-label="Закрыть меню"><X size={18}/></button></div><nav className="side-nav">{nav.map(([to,label,Icon])=><NavLink key={to} to={to} className={({isActive})=>isActive?'nav-link active':'nav-link'} onClick={()=>setMobileOpen(false)} title={label}><Icon size={17}/><span>{label}</span>{to==='/notifications'&&unreadCount>0&&<b className="nav-counter">{unreadCount>99?'99+':unreadCount}</b>}{to==='/tasks'&&tasks.length>0&&<b className="nav-counter nav-counter-neutral">{tasks.length>99?'99+':tasks.length}</b>}{to==='/recurring'&&recurringCount>0&&<b className="nav-counter nav-counter-neutral">{recurringCount>99?'99+':recurringCount}</b>}</NavLink>)}</nav><div className="sidebar-bottom"><button className="profile-link" onClick={()=>navigate('/profile')}><span className="avatar">{user.first_name?.[0]}{user.last_name?.[0]}</span><span className="profile-meta"><b>{user.first_name} {user.last_name}</b><small>{user.role==='admin'?'Администратор':'Пользователь'}</small></span><ChevronDown size={14}/></button><button className="nav-link" onClick={logout}><LogOut size={17}/><span>Выйти</span></button></div></aside>{mobileOpen&&<button className="mobile-backdrop" onClick={()=>setMobileOpen(false)} aria-label="Закрыть меню"/>}<div className="main-area"><header className="topbar"><button className="icon-btn mobile-menu" onClick={()=>setMobileOpen(true)} aria-label="Открыть меню"><Menu size={19}/></button><div className="topbar-context">Рабочее пространство <span>/</span> Команда</div><div className="topbar-actions"><label className="topbar-search"><Search size={17}/><input aria-label="Глобальный поиск" readOnly placeholder="Поиск по задачам, комментариям и команде…" onFocus={()=>setGlobalSearchOpen(true)} onClick={()=>setGlobalSearchOpen(true)}/>{shortcutsEnabled&&<kbd>Ctrl K</kbd>}</label><button className="icon-btn notification-shortcut" onClick={()=>navigate('/notifications')} aria-label="Уведомления"><Bell size={18}/>{unreadCount>0&&<i className="notification-dot"/>}</button><span className="topbar-user">{user.first_name} {user.last_name}</span><button className="icon-btn settings-shortcut" onClick={()=>navigate('/settings')} aria-label="Настройки"><Settings size={18}/></button><button className="icon-btn profile-shortcut" data-user-name={`${user.first_name} ${user.last_name}`} onClick={()=>navigate('/profile')} aria-label="Профиль"><CircleUserRound size={18}/></button></div></header><main className="page-content"><Routes>
 <Route path="/" element={<TasksPage tasks={tasks} loading={tasksQuery.isLoading} error={tasksQuery.error} onOpen={setSelected} onCreate={status=>{setCreateInitialStatus(status??'planned');setCreateOpen(true)}} search={search} setSearch={setSearch} status={filterStatus} setStatus={setFilterStatus} priority={filterPriority} setPriority={setFilterPriority} assignee={filterAssignee} setAssignee={setFilterAssignee} creator={filterCreator} setCreator={setFilterCreator} createdFrom={createdFrom} setCreatedFrom={setCreatedFrom} createdTo={createdTo} setCreatedTo={setCreatedTo} overdueOnly={overdueOnly} setOverdueOnly={setOverdueOnly} userId={user.id} shortcutsEnabled={shortcutsEnabled}/>}/>
 <Route path="/tasks" element={<TasksPage tasks={tasks} loading={tasksQuery.isLoading} error={tasksQuery.error} onOpen={setSelected} onCreate={status=>{setCreateInitialStatus(status??'planned');setCreateOpen(true)}} search={search} setSearch={setSearch} status={filterStatus} setStatus={setFilterStatus} priority={filterPriority} setPriority={setFilterPriority} assignee={filterAssignee} setAssignee={setFilterAssignee} creator={filterCreator} setCreator={setFilterCreator} createdFrom={createdFrom} setCreatedFrom={setCreatedFrom} createdTo={createdTo} setCreatedTo={setCreatedTo} overdueOnly={overdueOnly} setOverdueOnly={setOverdueOnly} userId={user.id} shortcutsEnabled={shortcutsEnabled}/>}/>
 <Route path="/analytics" element={<AnalyticsPage/>}/><Route path="/reports" element={<ReportsPage/>}/><Route path="/notifications" element={<NotificationsPage onOpenTask={async id=>{const t=await api.task(id);setSelected(t)}}/>}/><Route path="/archive" element={<ArchivePage onOpen={setSelected}/>}/><Route path="/recurring" element={<RecurringPage user={user} onOpenTask={async id=>{try{setSelected(await api.task(id))}catch{}}}/>}/><Route path="/admin" element={user.role==='admin'?<AdminPage/>:<div className="empty-state">Недостаточно прав</div>}/><Route path="/profile" element={<ProfilePage user={user} onUpdated={setUser} onLogout={()=>{clearSession();queryClient.clear();setUser(null);navigate('/')}}/>}/><Route path="/settings" element={<SettingsPage theme={theme} onThemeChange={setTheme} shortcutsEnabled={shortcutsEnabled} onShortcutsChange={setShortcutsEnabled}/>}/><Route path="/documentation" element={<DocumentationPage/>}/><Route path="*" element={<div className="empty-state">Страница не найдена</div>}/>
 </Routes></main></div>{appToast&&<div className="action-toast action-toast-error" role="alert"><Activity size={16}/><span>{appToast}</span><button type="button" aria-label="Закрыть" onClick={()=>setAppToast('')}><X size={14}/></button></div>}{notificationToast&&<button type="button" className="notification-toast" onClick={()=>{setNotificationToast(false);navigate('/notifications')}}><Bell size={17}/><span><b>{notificationsQuery.data?.items[0]?.title||'Новое уведомление'}</b><small>{notificationsQuery.data?.items[0]?.message||'Появилось новое уведомление'}</small></span><X size={15} onClick={event=>{event.stopPropagation();setNotificationToast(false)}}/></button>}{globalSearchOpen&&<GlobalSearch onClose={()=>setGlobalSearchOpen(false)} onOpenTask={async id=>{setGlobalSearchOpen(false);try{setSelected(await api.task(id))}catch{}}} onOpenRecurring={query=>{setGlobalSearchOpen(false);navigate('/recurring?search='+encodeURIComponent(query))}} onOpenPerson={id=>{setGlobalSearchOpen(false);setFilterAssignee(id);navigate('/tasks')}} onOpenNotifications={()=>{setGlobalSearchOpen(false);navigate('/notifications')}}/>}{selected&&<TaskDialog task={selected} user={user} shortcutsEnabled={shortcutsEnabled} onClose={()=>setSelected(null)} onChanged={()=>queryClient.invalidateQueries({queryKey:['tasks']})}/ >}{createOpen&&<CreateTask userIdForCreate={user.id} initialStatus={createInitialStatus} onClose={()=>setCreateOpen(false)} onCreated={()=>{setCreateOpen(false);queryClient.invalidateQueries({queryKey:['tasks']})}}/>}</div>
}











export default App
