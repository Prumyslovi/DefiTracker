package notifications

import "time"

type Notification struct {
	ID string `json:"id"`
	TaskID *string `json:"task_id,omitempty"`
	RequestID *string `json:"request_id,omitempty"`
	MeetingID *string `json:"meeting_id,omitempty"`
	Type string `json:"type"`
	Title string `json:"title"`
	Message string `json:"message"`
	IsRead bool `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
	ReadAt *time.Time `json:"read_at,omitempty"`
}

type Filter struct {
	Limit int
	Cursor string
	UnreadOnly bool
}

type Page struct {
	Items []Notification `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore bool `json:"has_more"`
	UnreadCount int64 `json:"unread_count"`
}
