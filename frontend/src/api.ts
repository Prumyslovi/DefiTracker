import { writeClientLog } from './logger'
import type { Comment, Dashboard, HistoryItem, HistoryReportItem, MonthlyReportTask, Notification, Page, RecurringOccurrence, RecurringSeries, RecurringSeriesComment, Task, User } from './types'

const API_BASE = import.meta.env.VITE_API_BASE_URL ?? '/api/v1'
import type { GlobalSearchResult, Note, HelpdeskRequest, PublicHelpdeskRequest, HelpdeskSubmitter, HelpdeskEvent, HelpdeskNotification, Meeting, MeetingCreateInput, MeetingResponseInput, MeetingRescheduleInput } from './types'

type Tokens = { access_token: string; refresh_token: string; expires_in: number; user: User }
let accessToken: string | null = null
let refreshToken: string | null = sessionStorage.getItem('defitracker.refresh')
let refreshPromise: Promise<boolean> | null = null

export function setSession(tokens: Tokens) {
  accessToken = tokens.access_token
  refreshToken = tokens.refresh_token
  sessionStorage.setItem('defitracker.refresh', tokens.refresh_token)
  sessionStorage.setItem('defitracker.user', JSON.stringify(tokens.user))
}
export function clearSession() {
  accessToken = null; refreshToken = null
  sessionStorage.removeItem('defitracker.refresh')
  sessionStorage.removeItem('defitracker.user')
}
export function updateStoredUser(user:User) { sessionStorage.setItem('defitracker.user',JSON.stringify(user)) }
export function getStoredUser(): User | null {
  try { const raw=sessionStorage.getItem('defitracker.user'); return raw ? JSON.parse(raw) as User : null }
  catch { return null }
}
async function refreshSession(): Promise<boolean> {
  if (!refreshToken) return false
  if (refreshPromise) return refreshPromise
  refreshPromise = (async () => {
    try {
      const response = await fetch(`${API_BASE}/auth/refresh`, {
        method:'POST', headers:{'Content-Type':'application/json'},
        body:JSON.stringify({refresh_token:refreshToken}),
      })
      if (!response.ok) { clearSession(); return false }
      const data = await response.json() as Tokens
      setSession(data); return true
    } catch { clearSession(); return false }
    finally { refreshPromise = null }
  })()
  return refreshPromise
}
const ERROR_TRANSLATIONS: Record<string, string> = {
  'invalid request': 'Проверьте правильность заполнения полей.',
  'invalid input': 'Переданы некорректные данные.',
  'task not found': 'Задача не найдена.',
  'forbidden': 'Недостаточно прав для выполнения операции.',
  'invalid director report input': 'Проверьте месяц, автора и содержимое отчёта.',
  'director report content is too large': 'Отчёт превышает допустимый размер 100 000 символов.',
  'director report operation failed': 'Не удалось выполнить операцию с месячным отчётом команды.',
  'invalid status transition': 'Такой переход между статусами недопустим.',
  'reason is required': 'Укажите причину изменения статуса.',
  'task operation failed': 'Не удалось выполнить операцию с задачей.',
  'helpdesk transition conflict': 'Статус заявки уже изменился или такой переход сейчас недопустим. Обновите заявку и повторите действие.',
  'invalid helpdesk input': 'Проверьте заполнение полей заявки.',
  'helpdesk item not found': 'Заявка или сотрудник не найдены.',
  'helpdesk operation failed': 'Не удалось выполнить операцию с заявкой. Повторите попытку или проверьте журнал backend.',
  'too many login attempts': 'Слишком много попыток входа. Попробуйте позже.',
  'authentication temporarily unavailable': 'Служба авторизации временно недоступна.',
}
async function request<T>(path:string, init:RequestInit = {}, retry=true):Promise<T> {
  // После перезагрузки access-токен находится только в памяти; сначала обновляем сессию по refresh-токену.
  // Это предотвращает пачку ожидаемых 401 на каждом первом запросе при открытии приложения.
  if (retry && !accessToken && refreshToken) await refreshSession()
  const headers = new Headers(init.headers)
  if (init.body && !(init.body instanceof FormData)) headers.set('Content-Type','application/json')
  if (accessToken) headers.set('Authorization',`Bearer ${accessToken}`)
  let response: Response
  try {
    response = await fetch(`${API_BASE}${path}`, {...init,headers})
  } catch (cause) {
    writeClientLog({
      level: 'error',
      category: 'network',
      message: `Network request failed: ${init.method ?? 'GET'} ${path}`,
      details: { method: init.method ?? 'GET', path, cause: cause instanceof Error ? cause.message : String(cause) },
    })
    const message='Не удалось связаться с сервером. Проверьте, запущен ли DefiTracker.'; if(typeof window!=='undefined')window.dispatchEvent(new CustomEvent('defitracker:toast',{detail:{message}})); throw new Error(message)
  }
  if (response.status===401 && retry) {
    if (refreshToken && await refreshSession()) return request<T>(path,init,false)
    if (typeof window!=='undefined') window.dispatchEvent(new CustomEvent('defitracker:unauthorized'))
  }
  if (!response.ok) {
    const body = await response.json().catch(()=>({}))
    const requestId = response.headers.get('X-Request-ID') ?? (typeof body.request_id === 'string' ? body.request_id : undefined)
    writeClientLog({
      level: response.status >= 500 ? 'error' : 'warning',
      category: 'http',
      message: `API request failed: ${init.method ?? 'GET'} ${path} (${response.status})`,
      details: {
        method: init.method ?? 'GET',
        path,
        status: response.status,
        requestId,
        serverError: typeof body.error === 'string' ? body.error : undefined,
      },
    })
    const conflict=body.conflict
    const overlap=conflict&&typeof conflict.title==='string'&&typeof conflict.participant==='string'&&typeof conflict.starts_at==='string'&&typeof conflict.ends_at==='string'
    const localDate=(value:string)=>new Date(value).toLocaleString('ru-RU',{dateStyle:'short',timeStyle:'short'})
    const message = overlap ? 'Участник '+conflict.participant+' уже занят: «'+conflict.title+'», '+localDate(conflict.starts_at)+' — '+localDate(conflict.ends_at)+'. Измените время или отмените создание.' : typeof body.error === 'string' ? (ERROR_TRANSLATIONS[body.error] ?? 'Не удалось выполнить запрос. Проверьте данные и повторите попытку.') : 'Не удалось выполнить запрос. Проверьте подключение и повторите попытку.'
    const error = new Error(message) as Error & {status:number; requestId?:string}
    error.status=response.status; error.requestId=requestId; if(typeof window!=='undefined')window.dispatchEvent(new CustomEvent('defitracker:toast',{detail:{message}})); throw error
  }
  if (response.status===204) return undefined as T
  return response.json() as Promise<T>
}
export const api = {
  notes:()=>request<{items:Note[]}>('/notes'),
  saveNote:(id:string,input:unknown)=>request<Note>(id?'/notes/'+encodeURIComponent(id):'/notes',{method:id?'PUT':'POST',body:JSON.stringify(input)}),
  deleteNote:(id:string)=>request<void>('/notes/'+encodeURIComponent(id),{method:'DELETE'}),
  deletedNotes:()=>request<{items:Array<{id:string;title:string;owner_first_name:string;owner_last_name:string;deleted_at:string;attachments_count:number}>}>('/notes/deleted'),
  restoreNote:(id:string)=>request<void>('/notes/'+encodeURIComponent(id)+'/restore',{method:'POST'}),
  uploadNoteAttachment:(id:string,file:File)=>{const body=new FormData();body.append('file',file);return request<{id:string;name:string;media_type:string;size_bytes:number}>('/notes/'+encodeURIComponent(id)+'/attachments',{method:'POST',body})},
  deleteNoteAttachment:(id:string,attachmentId:string)=>request<void>('/notes/'+encodeURIComponent(id)+'/attachments/'+encodeURIComponent(attachmentId),{method:'DELETE'}),
  downloadNoteAttachment:async(id:string,attachmentId:string)=>{const path='/notes/'+encodeURIComponent(id)+'/attachments/'+encodeURIComponent(attachmentId);let response=await fetch(API_BASE+path,{headers:accessToken?{Authorization:'Bearer '+accessToken}:{}});if(response.status===401&&refreshToken&&await refreshSession())response=await fetch(API_BASE+path,{headers:accessToken?{Authorization:'Bearer '+accessToken}:{}});if(!response.ok)throw new Error('Не удалось открыть вложение');return response.blob()},
  helpdeskRequests:()=>request<{items:HelpdeskRequest[];new_count:number;deferred_count:number}>('/helpdesk/requests'),
  helpdeskRequest:(id:string)=>request<HelpdeskRequest>('/helpdesk/requests/'+encodeURIComponent(id)),
  deactivateHelpdeskSubmitter:(id:string)=>request<void>('/helpdesk/submitters/'+encodeURIComponent(id),{method:'DELETE'}),
  helpdeskSubmitters:()=>request<{items:HelpdeskSubmitter[]}>('/helpdesk/submitters'),
  createHelpdeskSubmitter:(input:unknown)=>request<{submitter:HelpdeskSubmitter;form_token:string}>('/helpdesk/submitters',{method:'POST',body:JSON.stringify(input)}),
  rotateHelpdeskSubmitterLink:(id:string)=>request<{form_token:string}>('/helpdesk/submitters/'+encodeURIComponent(id)+'/link',{method:'POST'}),
  createHelpdeskRequest:(input:unknown)=>request<HelpdeskRequest>('/helpdesk/requests',{method:'POST',body:JSON.stringify(input)}),
  updateHelpdeskDetails:(id:string,input:unknown)=>request<HelpdeskRequest>('/helpdesk/requests/'+encodeURIComponent(id)+'/details',{method:'PATCH',body:JSON.stringify(input)}),
  helpdeskStatus:(id:string,input:unknown)=>request<HelpdeskRequest>('/helpdesk/requests/'+encodeURIComponent(id)+'/status',{method:'PATCH',body:JSON.stringify(input)}),
  linkHelpdeskTask:(id:string,task_id:string)=>request<HelpdeskRequest>('/helpdesk/requests/'+encodeURIComponent(id)+'/tasks',{method:'POST',body:JSON.stringify({task_id})}),
  unlinkHelpdeskTask:(id:string,task_id:string)=>request<void>('/helpdesk/requests/'+encodeURIComponent(id)+'/tasks/'+encodeURIComponent(task_id),{method:'DELETE'}),
  helpdeskEvents:(id:string)=>request<{items:HelpdeskEvent[]}>('/helpdesk/requests/'+encodeURIComponent(id)+'/events'),
  publicHelpdeskForm:(token:string)=>request<{submitter:HelpdeskSubmitter}>('/helpdesk/form/'+encodeURIComponent(token),{},false),
  publicHelpdeskRequests:(token:string)=>request<{items:PublicHelpdeskRequest[]}>('/helpdesk/form/'+encodeURIComponent(token)+'/requests',{},false),
  submitHelpdesk:(token:string,input:unknown)=>request<HelpdeskRequest>('/helpdesk/form/'+encodeURIComponent(token)+'/requests',{method:'POST',body:JSON.stringify(input)},false),
  publicHelpdeskNotifications:(token:string)=>request<{items:HelpdeskNotification[]}>('/helpdesk/form/'+encodeURIComponent(token)+'/notifications',{},false),
  publicMeetingDirectory:(token:string)=>request<{internal:Array<import('./types').MeetingPersonOption>;submitters:Array<import('./types').MeetingPersonOption>}>('/helpdesk/form/'+encodeURIComponent(token)+'/meeting-directory',{},false),
  createPublicMeeting:(token:string,input:MeetingCreateInput)=>request<{id:string}>('/helpdesk/form/'+encodeURIComponent(token)+'/meetings',{method:'POST',body:JSON.stringify(input)},false),
  savePublicMeetingAttendance:(token:string,id:string,input:{participant_type:'internal'|'submitter'|'external';participant_id:string;attended:boolean})=>request<void>('/helpdesk/form/'+encodeURIComponent(token)+'/meetings/'+encodeURIComponent(id)+'/attendance',{method:'PATCH',body:JSON.stringify(input)},false),
  savePublicMeetingResult:(token:string,id:string,input:{outcome?:string;attendance:Array<{participant_type:'internal'|'submitter'|'external';participant_id:string;attended:boolean}>})=>request<void>('/helpdesk/form/'+encodeURIComponent(token)+'/meetings/'+encodeURIComponent(id)+'/result',{method:'PATCH',body:JSON.stringify(input)},false),
  savePublicMeetingOutcome:(token:string,id:string,outcome:string)=>request<void>('/helpdesk/form/'+encodeURIComponent(token)+'/meetings/'+encodeURIComponent(id)+'/outcome',{method:'PATCH',body:JSON.stringify({outcome})},false),
  reschedulePublicMeeting:(token:string,id:string,input:MeetingRescheduleInput)=>request<void>('/helpdesk/form/'+encodeURIComponent(token)+'/meetings/'+encodeURIComponent(id)+'/reschedule',{method:'PATCH',body:JSON.stringify(input)},false),
  acceptPublicMeetingProposal:(token:string,id:string,kind:'internal'|'submitter',participant:string)=>request<void>('/helpdesk/form/'+encodeURIComponent(token)+'/meetings/'+encodeURIComponent(id)+'/proposals/'+kind+'/'+encodeURIComponent(participant)+'/accept',{method:'PATCH'},false),
  publicHelpdeskMeetings:(token:string)=>request<{items:import('./types').PublicMeeting[]}>('/helpdesk/form/'+encodeURIComponent(token)+'/meetings',{},false),
  respondPublicMeeting:(token:string,id:string,input:MeetingResponseInput)=>request<void>('/helpdesk/form/'+encodeURIComponent(token)+'/meetings/'+encodeURIComponent(id)+'/response',{method:'PATCH',body:JSON.stringify(input)},false),
  meetingSubmitters:()=>request<{items:Array<{id:string;first_name:string;last_name:string;department:string}>}>('/meetings/submitters'),
  meetings:()=>request<{items:Meeting[]}>('/meetings'),
  createMeeting:(input:MeetingCreateInput)=>request<Meeting>('/meetings',{method:'POST',body:JSON.stringify(input)}),
  respondMeeting:(id:string,input:MeetingResponseInput)=>request<void>('/meetings/'+encodeURIComponent(id)+'/response',{method:'PATCH',body:JSON.stringify(input)}),
  rescheduleMeeting:(id:string,input:MeetingRescheduleInput)=>request<void>('/meetings/'+encodeURIComponent(id)+'/reschedule',{method:'PATCH',body:JSON.stringify(input)}),
  saveMeetingResult:(id:string,input:{outcome?:string;attendance:Array<{participant_type:'internal'|'submitter'|'external';participant_id:string;attended:boolean}>})=>request<void>('/meetings/'+encodeURIComponent(id)+'/result',{method:'PATCH',body:JSON.stringify(input)}),
  saveMeetingOutcome:(id:string,outcome:string)=>request<void>('/meetings/'+encodeURIComponent(id)+'/outcome',{method:'PATCH',body:JSON.stringify({outcome})}),
  saveMeetingAttendance:(id:string,input:{participant_type:'internal'|'submitter'|'external';participant_id:string;attended:boolean})=>request<void>('/meetings/'+encodeURIComponent(id)+'/attendance',{method:'PATCH',body:JSON.stringify(input)}),
  acceptMeetingProposal:(id:string,type:'internal'|'submitter',participantId:string)=>request<void>('/meetings/'+encodeURIComponent(id)+'/proposals/'+type+'/'+encodeURIComponent(participantId)+'/accept',{method:'PATCH'}),
  uploadHelpdeskAttachment:(token:string,id:string,file:File)=>{const body=new FormData();body.append('file',file);return request<{id:string;name:string;media_type:string;size_bytes:number}>('/helpdesk/form/'+encodeURIComponent(token)+'/requests/'+encodeURIComponent(id)+'/attachments',{method:'POST',body},false)},
  deletePublicHelpdeskAttachment:(token:string,id:string,attachmentId:string)=>request<void>('/helpdesk/form/'+encodeURIComponent(token)+'/requests/'+encodeURIComponent(id)+'/attachments/'+encodeURIComponent(attachmentId),{method:'DELETE'},false),
  downloadPublicHelpdeskAttachment:async(token:string,id:string,attachmentId:string)=>{const path='/helpdesk/form/'+encodeURIComponent(token)+'/requests/'+encodeURIComponent(id)+'/attachments/'+encodeURIComponent(attachmentId);const response=await fetch(API_BASE+path);if(!response.ok)throw new Error('Не удалось открыть вложение');return response.blob()},
  uploadHelpdeskRequestAttachment:(id:string,file:File)=>{const body=new FormData();body.append('file',file);return request<{id:string;name:string;media_type:string;size_bytes:number}>('/helpdesk/requests/'+encodeURIComponent(id)+'/attachments',{method:'POST',body})},
  deleteHelpdeskAttachment:(id:string,attachmentId:string)=>request<void>('/helpdesk/requests/'+encodeURIComponent(id)+'/attachments/'+encodeURIComponent(attachmentId),{method:'DELETE'}),
  downloadHelpdeskAttachment:async(id:string,attachmentId:string)=>{const path='/helpdesk/requests/'+encodeURIComponent(id)+'/attachments/'+encodeURIComponent(attachmentId);let response=await fetch(API_BASE+path,{headers:accessToken?{Authorization:'Bearer '+accessToken}:{}});if(response.status===401&&refreshToken&&await refreshSession())response=await fetch(API_BASE+path,{headers:accessToken?{Authorization:'Bearer '+accessToken}:{}});if(!response.ok)throw new Error('Не удалось скачать вложение');return response.blob()},
  search:(query:string)=>request<{items:GlobalSearchResult[]}>(`/search?q=${encodeURIComponent(query)}`),
  createLoginSession:(email:string)=>request<{session_id:string;expires_in:number}>('/auth/login/session',{method:'POST',body:JSON.stringify({email})},false),
  login:(session_id:string,password:string)=>request<Tokens>('/auth/login',{method:'POST',body:JSON.stringify({session_id,password})},false),
  logout:async()=>{try{if(refreshToken)await request<void>('/auth/logout',{method:'POST',body:JSON.stringify({refresh_token:refreshToken})},false)}finally{clearSession()}},
  me:()=>request<{id:string;role:string}>('/auth/me'),
  updateOwnProfile:(input:unknown)=>request<User>('/users/me/profile',{method:'PATCH',body:JSON.stringify(input)}),
  changeOwnPassword:(current_password:string,new_password:string)=>request<void>('/users/me/password',{method:'PATCH',body:JSON.stringify({current_password,new_password})}),
  tasks:(params:URLSearchParams)=>request<Page<Task>>(`/tasks?${params}`),
  task:(id:string)=>request<Task>(`/tasks/${encodeURIComponent(id)}`),
  taskHelpdeskRequests:(id:string)=>request<{items:Array<{id:string;title:string;status:string;submitted_at:string}>}>(`/tasks/${encodeURIComponent(id)}/helpdesk-requests`),
  taskAttachments:(id:string)=>request<{items:Array<{id:string;name:string;media_type:string;size_bytes:number;created_at:string}>}>(`/tasks/${encodeURIComponent(id)}/attachments`),
  uploadTaskAttachment:(id:string,file:File)=>{const body=new FormData();body.append('file',file);return request<{id:string;name:string;media_type:string;size_bytes:number;created_at:string}>(`/tasks/${encodeURIComponent(id)}/attachments`,{method:'POST',body})},
  deleteTaskAttachment:(id:string,attachmentId:string)=>request<void>(`/tasks/${encodeURIComponent(id)}/attachments/${encodeURIComponent(attachmentId)}`,{method:'DELETE'}),
  downloadTaskAttachment:async(id:string,attachmentId:string)=>{const path=`/tasks/${encodeURIComponent(id)}/attachments/${encodeURIComponent(attachmentId)}`;let response=await fetch(API_BASE+path,{headers:accessToken?{Authorization:'Bearer '+accessToken}:{}});if(response.status===401&&refreshToken&&await refreshSession())response=await fetch(API_BASE+path,{headers:accessToken?{Authorization:'Bearer '+accessToken}:{}});if(!response.ok)throw new Error('Не удалось открыть вложение задачи');return response.blob()},
  createTask:(input:unknown)=>request<Task>('/tasks',{method:'POST',body:JSON.stringify(input)}),
  updateTask:(id:string,input:unknown)=>request<Task>(`/tasks/${encodeURIComponent(id)}`,{method:'PATCH',body:JSON.stringify(input)}),
  transition:(id:string,status:string,reason='')=>request<Task>(`/tasks/${encodeURIComponent(id)}/status`,{method:'POST',body:JSON.stringify({status,reason})}),
  archive:(id:string,archived:boolean)=>request<void>(`/tasks/${encodeURIComponent(id)}/${archived?'archive':'unarchive'}`,{method:'POST'}),
  history:(id:string,cursor='')=>request<Page<HistoryItem>>(`/tasks/${encodeURIComponent(id)}/history?limit=50&cursor=${encodeURIComponent(cursor)}`),
  historyReport:(params:URLSearchParams)=>request<Page<HistoryReportItem>>(`/reports/history?${params.toString()}`),
  directorReport:(month:string)=>request<{month:string;content:string;updated_at?:string}>(`/reports/director/${encodeURIComponent(month)}`),
  monthlyReportTasks:(month:string)=>request<{items:MonthlyReportTask[]}>(`/reports/director/${encodeURIComponent(month)}/tasks`),
  saveDirectorReport:(month:string,content:string)=>request<{month:string;content:string;updated_at?:string}>(`/reports/director/${encodeURIComponent(month)}`,{method:'PUT',body:JSON.stringify({content})}),
  comments:(id:string,cursor='')=>request<Page<Comment>>(`/tasks/${encodeURIComponent(id)}/comments?limit=50&cursor=${encodeURIComponent(cursor)}`),
  addComment:(id:string,content:string)=>request<Comment>(`/tasks/${encodeURIComponent(id)}/comments`,{method:'POST',body:JSON.stringify({content})}),
  editComment:(id:string,content:string)=>request<Comment>(`/tasks/comments/${encodeURIComponent(id)}`,{method:'PATCH',body:JSON.stringify({content})}),
  dashboard:(from:string,to:string,assignedTo="")=>request<Dashboard>(`/analytics/dashboard?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}&assigned_to=${encodeURIComponent(assignedTo)}`),
  directory:()=>request<{items:Array<Pick<User,"id"|"first_name"|"last_name"|"avatar_path"|"availability"|"role">>}>("/users/directory"),
  notifications:(cursor='')=>request<Page<Notification>&{unread_count:number}>(`/notifications?limit=50&cursor=${encodeURIComponent(cursor)}`),
  markRead:(id:string)=>request<void>(`/notifications/${encodeURIComponent(id)}/read`,{method:'PATCH'}),
  markAllRead:()=>request<{updated:number}>('/notifications/read-all',{method:'PATCH'}),
  users:()=>request<{items:User[];page:number;limit:number}>('/users?limit=100&page=1'),
  createUser:(input:unknown)=>request<User>('/users',{method:'POST',body:JSON.stringify(input)}),
  updateAccess:(id:string,input:unknown)=>request<User>(`/users/${encodeURIComponent(id)}/access`,{method:'PATCH',body:JSON.stringify(input)}),
  resetPassword:(id:string,password:string)=>request<void>(`/users/${encodeURIComponent(id)}/password`,{method:'PATCH',body:JSON.stringify({password})}),
  recurring:()=>request<{items:RecurringSeries[]}>('/recurring'),
  createRecurring:(input:unknown)=>request<RecurringSeries>('/recurring',{method:'POST',body:JSON.stringify(input)}),
  updateRecurring:(id:string,input:unknown)=>request<RecurringSeries>(`/recurring/${encodeURIComponent(id)}`,{method:'PATCH',body:JSON.stringify(input)}),
  recurringComments:(id:string)=>request<{items:RecurringSeriesComment[]}>(`/recurring/${encodeURIComponent(id)}/comments`),
  addRecurringComment:(id:string,content:string)=>request<RecurringSeriesComment>(`/recurring/${encodeURIComponent(id)}/comments`,{method:'POST',body:JSON.stringify({content})}),
  updateRecurringStatus:(id:string,status:string)=>request<RecurringSeries>(`/recurring/${encodeURIComponent(id)}/status`,{method:'PATCH',body:JSON.stringify({status})}),
  recurringOccurrences:(id:string)=>request<{items:RecurringOccurrence[]}>(`/recurring/${encodeURIComponent(id)}/occurrences`),
  decideContinuation:(id:string,decision:string)=>request<void>(`/recurring/occurrences/${encodeURIComponent(id)}/continuation`,{method:'PATCH',body:JSON.stringify({decision})}),
}
export function restoreRefreshToken() { return refreshSession() }
export async function fetchAllTasks(filters:URLSearchParams):Promise<Task[]> {
  const params = new URLSearchParams(filters)
  params.set('limit','100')
  const result:Task[]=[]
  let cursor=''
  for(let page=0;page<100;page++){
    if(cursor) params.set('cursor',cursor); else params.delete('cursor')
    const data=await request<Page<Task>>(`/tasks?${params.toString()}`)
    result.push(...data.items)
    if(!data.has_more||!data.next_cursor) return result
    cursor=data.next_cursor
  }
  throw new Error('Слишком большой отчёт: сузьте период или фильтры')
}

export async function fetchAllHistoryReport(filters:URLSearchParams):Promise<HistoryReportItem[]> {
 const params=new URLSearchParams(filters);params.set('limit','100')
 const result:HistoryReportItem[]=[];let cursor=''
 for(let page=0;page<100;page++){
  if(cursor)params.set('cursor',cursor);else params.delete('cursor')
  const data=await api.historyReport(params);result.push(...data.items)
  if(!data.has_more||!data.next_cursor)return result
  cursor=data.next_cursor
 }
 throw new Error('Слишком много событий для одного отчёта. Уточните период или фильтры')
}
