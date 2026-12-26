package reports

import "time"

type DirectorReport struct {
	Month string     `json:"month"`
	Content string   `json:"content"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}
