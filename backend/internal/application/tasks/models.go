package tasks

import "time"

type Task struct {
	ID          string          `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Type        string          `json:"type"`
	Status      string          `json:"status"`
	Priority    string          `json:"priority"`
	CreatedBy   string          `json:"created_by"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	ArchivedAt  *time.Time      `json:"archived_at,omitempty"`
	CycleNumber int             `json:"cycle_number"`
	StartedAt   *time.Time      `json:"working_started_at"`
	WorkingStartedDate *string `json:"working_started_date,omitempty"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	TestingAt *time.Time `json:"testing_at,omitempty"`
	PlannedStartDate *time.Time `json:"planned_start_date,omitempty"`
	PlannedDueDate   *time.Time `json:"planned_due_date,omitempty"`
	AssigneeIDs []string        `json:"assignee_ids"`
}

type CreateInput struct {
	Title            string
	Description      string
	Priority         string
	PlannedStartDate *time.Time
	PlannedDueDate   *time.Time
	AssigneeIDs      []string
	HelpdeskRequestIDs []string
}

type UpdateInput struct {
	Title            *string
	Description      *string
	Priority         *string
	PlannedStartDate **time.Time
	PlannedDueDate   **time.Time
	AddAssigneeIDs   []string
	RemoveAssigneeIDs []string
	AddHelpdeskRequestIDs []string
}

type Filter struct {
	Status       string
	Priority     string
	Type         string
	Search       string
	AssignedTo   string
	CreatedBy string
	CreatedFrom *time.Time
	CreatedTo *time.Time
	OverdueOnly bool
	IncludeArchived bool
	Cursor       string
	Limit        int
}

type Page struct {
	Items      []Task `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}

type HistoryItem struct {
	ID        string     `json:"id"`
	Type      string     `json:"type"`
	OldValue  string     `json:"old_value,omitempty"`
	NewValue  string     `json:"new_value,omitempty"`
	Reason    string     `json:"reason,omitempty"`
	ActorID   *string    `json:"actor_id,omitempty"`
	ActorName string `json:"actor_name,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type Comment struct {
	ID        string    `json:"id"`
	TaskID    string    `json:"task_id"`
	AuthorID  string    `json:"author_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}



type HistoryPage struct {
	Items []HistoryItem `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore bool `json:"has_more"`
}
type CommentPage struct {
	Items []Comment `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore bool `json:"has_more"`
}

type HistoryReportFilter struct {
 From *time.Time
 To *time.Time
 ActorID string
 TaskID string
 EventType string
 Limit int
 Cursor string
}
type HistoryReportItem struct {
 ID string `json:"id"`
 TaskID string `json:"task_id"`
 TaskTitle string `json:"task_title"`
 EventType string `json:"event_type"`
 OldValue string `json:"old_value,omitempty"`
 NewValue string `json:"new_value,omitempty"`
 Reason string `json:"reason,omitempty"`
 ActorID string `json:"actor_id"`
 ActorFirstName string `json:"actor_first_name"`
 ActorLastName string `json:"actor_last_name"`
 CreatedAt time.Time `json:"created_at"`
 Status string `json:"status,omitempty"`
 DurationSeconds *int64 `json:"duration_seconds,omitempty"`
}
type HistoryReportPage struct {
 Items []HistoryReportItem `json:"items"`
 NextCursor string `json:"next_cursor,omitempty"`
 HasMore bool `json:"has_more"`
}
