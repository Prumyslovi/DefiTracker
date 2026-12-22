package recurrence

import "time"

type Series struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Description string `json:"description"`
	ResponsibleID string `json:"responsible_id"`
	IntervalValue int `json:"interval_value"`
	IntervalUnit string `json:"interval_unit"`
	NextDueDate time.Time `json:"next_due_date"`
	Status string `json:"status"`
	CreatedBy string `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	AssigneeIDs []string `json:"assignee_ids"`
	ReminderDaysBefore int `json:"reminder_days_before"`
}

type Occurrence struct {
	ID string `json:"id"`
	SeriesID string `json:"series_id"`
	TaskID string `json:"task_id"`
	PeriodNumber int `json:"period_number"`
	PeriodStart time.Time `json:"period_start"`
	PeriodDue time.Time `json:"period_due"`
	Continuation string `json:"continuation"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateInput struct {
	Title string
	Description string
	ResponsibleID string
	IntervalValue int
	IntervalUnit string
	NextDueDate time.Time
	AssigneeIDs []string
	ReminderDaysBefore int
}

type Comment struct {
	ID string `json:"id"`
	SeriesID string `json:"series_id"`
	AuthorID string `json:"author_id"`
	Content string `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
