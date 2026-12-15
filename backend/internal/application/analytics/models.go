package analytics

import "time"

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
}
