package analytics

import "time"

type TrendPoint struct { Date string `json:"date"`; Created int64 `json:"created"`; Completed int64 `json:"completed"` }
type EmployeeLoad struct { UserID string `json:"user_id"`; FirstName string `json:"first_name"`; LastName string `json:"last_name"`; OpenTasks int64 `json:"open_tasks"`; OverdueTasks int64 `json:"overdue_tasks"`; TasksByStatus map[string]int64 `json:"tasks_by_status"`
	MeetingsByResponse map[string]int64 `json:"meetings_by_response"`
	MeetingsByStatus map[string]int64 `json:"meetings_by_status"`; MeetingsCount int64 `json:"meetings_count"`; MeetingsMinutes float64 `json:"meetings_minutes"` }

type Dashboard struct {
	From time.Time `json:"from"`
	To time.Time `json:"to"`
	OpenTasks int64 `json:"open_tasks"`
	OverdueTasks int64 `json:"overdue_tasks"`
	CreatedInPeriod int64 `json:"created_in_period"`
	CompletedInPeriod int64 `json:"completed_in_period"`
	AverageCycleHours float64 `json:"average_cycle_hours"`
	ByStatus map[string]int64 `json:"by_status"`
	ByPriority map[string]int64 `json:"by_priority"`
	Trend []TrendPoint `json:"trend"`
	EmployeeLoad []EmployeeLoad `json:"employee_load"`
}
