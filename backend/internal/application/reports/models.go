package reports

import "time"

type MonthlyTask struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Description string `json:"description"`
	Status string `json:"status"`
	CycleNumber int `json:"cycle_number"`
	FinishedAt time.Time `json:"finished_at"`
	AssigneeIDs []string `json:"assignee_ids"`
}

type DirectorReport struct {
	Month string     `json:"month"`
	Content string   `json:"content"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}
