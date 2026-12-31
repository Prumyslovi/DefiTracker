export type Availability = 'available'|'busy'|'away'
export type Role = 'admin' | 'user'
export type TaskStatus = 'planned' | 'in_progress' | 'reassessment' | 'testing' | 'successful' | 'not_relevant'
export type Priority = 'undefined' | 'low' | 'normal' | 'high' | 'critical'

export interface User {
  id: string; email: string; first_name: string; last_name: string
  role: Role; is_active: boolean; avatar_path?: string | null; availability?: Availability
}
export interface Task {
  id: string; title: string; description: string; type: 'standard' | 'regular'
  status: TaskStatus; priority: Priority; created_by: string
  created_at: string; updated_at: string; archived_at?: string | null
  cycle_number: number; working_started_at?: string | null
  working_started_date?: string | null; completed_at?: string | null
  testing_at?: string | null
  planned_start_date?: string | null; planned_due_date?: string | null
  assignee_ids: string[]
}
export interface Page<T> { items: T[]; next_cursor?: string; has_more: boolean }
export interface Comment {
  id: string; task_id: string; author_id: string; content: string
  created_at: string; updated_at: string
}
export interface HistoryItem {
  id: string; type: string; old_value?: string; new_value?: string
  reason?: string; actor_id?: string; actor_name?: string; created_at: string
}
export interface Notification {
  id: string; task_id?: string; request_id?: string; meeting_id?: string; type: string; title: string; message: string
  is_read: boolean; created_at: string; read_at?: string
}
export interface TrendPoint { date:string; created:number; completed:number }
export interface EmployeeLoad { user_id:string; first_name:string; last_name:string; open_tasks:number; overdue_tasks:number; tasks_by_status:Partial<Record<TaskStatus,number>>; meetings_by_response:Partial<Record<'pending'|'attending'|'not_attending'|'time_proposed',number>>; meetings_by_status:Partial<Record<'scheduled'|'cancelled',number>>; meetings_count:number; meetings_minutes:number }
export interface Dashboard {
  from: string; to: string; open_tasks: number; overdue_tasks: number
  created_in_period: number; completed_in_period: number
  average_cycle_hours: number; by_status: Record<string, number>
  by_priority: Record<string, number>; trend:TrendPoint[]; employee_load:EmployeeLoad[]
}
export const STATUSES: TaskStatus[] = ['planned','in_progress','reassessment','testing','successful','not_relevant']
export const STATUS_LABELS: Record<TaskStatus,string> = {
  planned:'Запланировано', in_progress:'В работе', reassessment:'Переоценка',
  testing:'Тестирование', successful:'Успешно', not_relevant:'Неактуально',
}
export const PRIORITY_LABELS: Record<Priority,string> = {
  undefined:'Не определено', low:'Низкий', normal:'Обычный', high:'Высокий', critical:'Критический',
}
export interface RecurringSeries {
 id:string; title:string; description:string; responsible_id:string
 interval_value:number; interval_unit:'day'|'week'|'month'|'year'
 next_due_date:string; status:'active'|'paused'|'stopped'
 created_by:string; created_at:string; updated_at:string; assignee_ids:string[]; reminder_days_before:number
}
export interface RecurringSeriesComment {
 id:string; series_id:string; author_id:string; content:string; created_at:string; updated_at:string
}
export interface RecurringOccurrence {
 id:string; series_id:string; task_id:string; period_number:number
 period_start:string; period_due:string; continuation:'pending'|'continued'|'skipped'
 created_at:string
}

export interface MonthlyReportTask {
  id:string; title:string; description:string; status:'successful'|'testing'
  cycle_number:number; finished_at:string; assignee_ids:string[]
}

export interface HistoryReportItem {
 id:string; task_id:string; task_title:string; event_type:string
 old_value?:string; new_value?:string; reason?:string; actor_id:string
 actor_first_name:string; actor_last_name:string; created_at:string; status?:string; duration_seconds?:number
}

export interface GlobalSearchResult {
  id: string
  type: 'task'|'comment'|'recurring'|'person'|'notification'|'history'
  title: string
  subtitle: string
  task_id?: string
  updated_at: string
}

export interface NoteAttachment { id:string; name:string; media_type:string; size_bytes:number; created_at?:string }
export interface Note { id:string; title:string; content:string; color:string; is_pinned:boolean; created_at:string; updated_at:string; attachments:NoteAttachment[] }
export type HelpdeskStatus='new'|'under_review'|'accepted'|'rejected'|'deferred'|'completed'
export interface HelpdeskSubmitter { id:string; first_name:string; last_name:string; department:string; is_active:boolean; created_at:string; form_token?:string }
export interface HelpdeskAttachment { id:string; name:string; media_type:string; size_bytes:number }
export interface HelpdeskTaskLink { task_id:string; title:string; status:TaskStatus; linked_at:string }
export interface PublicHelpdeskRequest { id:string; title:string; impact:HelpdeskRequest['impact']; status:HelpdeskStatus; submitted_at:string; next_reminder_at?:string; attachments:HelpdeskAttachment[] }
export interface HelpdeskRequest { id:string; submitter_id:string; first_name:string; last_name:string; department:string; title:string; description:string; developer_note?:string; impact:'financial_risk'|'work_blocked'|'regulatory'|'time_optimization'|'work_convenience'; status:HelpdeskStatus; rejection_reason?:string; deferred_until?:string; next_reminder_at?:string; submitted_at:string; updated_at:string; tasks:HelpdeskTaskLink[]; attachments?:HelpdeskAttachment[] }
export interface HelpdeskEvent { id:string; actor_id?:string; event_type:string; old_value?:string; new_value?:string; reason?:string; created_at:string }
export interface HelpdeskNotification { id:string; request_id?:string; meeting_id?:string; title:string; message:string; created_at:string; read_at?:string }
export type MeetingLocationType = ''|'place'|'call'|'video'
export type MeetingResponse = 'pending'|'attending'|'not_attending'|'time_proposed'
export interface MeetingParticipant { user_id:string; first_name:string; last_name:string; response:MeetingResponse; attended:boolean|null; proposed_start_at?:string; proposed_end_at?:string; response_comment?:string; responded_at?:string }
export interface MeetingSubmitterParticipant { submitter_id:string; first_name:string; last_name:string; department:string; response:MeetingResponse; attended:boolean|null; proposed_start_at?:string; proposed_end_at?:string; response_comment?:string; responded_at?:string }
export interface MeetingExternalParticipant { id:string; company:string; first_name:string; last_name:string; contact:string; attended:boolean|null }
export interface Meeting { id:string; title:string; purpose:string; description:string; location_type:MeetingLocationType; location_details:string; created_by_submitter?:string; starts_at:string; ends_at:string; status:'scheduled'|'cancelled'|'completed'; created_by:string; created_at:string; updated_at:string; is_participant:boolean; outcome:string; internal_participants:MeetingParticipant[]; submitter_participants:MeetingSubmitterParticipant[]; external_participants:MeetingExternalParticipant[] }
export interface MeetingCreateInput { title:string; purpose:string; description:string; location_type:MeetingLocationType; location_details:string; starts_at:string; ends_at:string; internal_participant_ids:string[]; submitter_ids:string[]; external_participants:Omit<MeetingExternalParticipant,'id'|'attended'>[] }
export interface MeetingResponseInput { response:MeetingResponse; proposed_start_at?:string|null; proposed_end_at?:string|null; comment?:string }
export interface MeetingRescheduleInput { starts_at:string; ends_at:string }
export interface PublicMeeting { id:string; title:string; purpose:string; description:string; location_type:MeetingLocationType; location_details:string; created_by:string; created_by_submitter?:string; is_organizer:boolean; internal_participants:MeetingParticipant[]; submitter_participants:MeetingSubmitterParticipant[]; external_participants:MeetingExternalParticipant[]; starts_at:string; ends_at:string; status:'scheduled'|'cancelled'|'completed'; outcome:string; my_response:MeetingResponse; proposed_start_at?:string; proposed_end_at?:string; response_comment?:string; responded_at?:string }


export type MeetingPersonOption=Pick<User,'id'|'first_name'|'last_name'|'avatar_path'|'availability'> & {department?:string}
