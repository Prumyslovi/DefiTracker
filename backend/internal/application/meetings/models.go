package meetings

import "time"

type ExternalParticipantInput struct {
	Company   string `json:"company"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Contact   string `json:"contact"`
}

type CreateInput struct {
	Title                  string                     `json:"title"`
	Purpose                string                     `json:"purpose"`
	Description            string                     `json:"description"`
	LocationType           string                     `json:"location_type"`
	LocationDetails        string                     `json:"location_details"`
	StartsAt               time.Time                  `json:"starts_at"`
	EndsAt                 time.Time                  `json:"ends_at"`
	InternalParticipantIDs []string                   `json:"internal_participant_ids"`
	SubmitterIDs           []string                   `json:"submitter_ids"`
	ExternalParticipants   []ExternalParticipantInput `json:"external_participants"`
}

type ResponseInput struct {
	Response        string     `json:"response"`
	ProposedStartAt *time.Time `json:"proposed_start_at"`
	ProposedEndAt   *time.Time `json:"proposed_end_at"`
	Comment         string     `json:"comment"`
}

type InternalParticipant struct {
	UserID          string     `json:"user_id"`
	FirstName       string     `json:"first_name"`
	LastName        string     `json:"last_name"`
	Response        string     `json:"response"`
	Attended        *bool      `json:"attended"`
	ProposedStartAt *time.Time `json:"proposed_start_at,omitempty"`
	ProposedEndAt   *time.Time `json:"proposed_end_at,omitempty"`
	ResponseComment string     `json:"response_comment,omitempty"`
	RespondedAt     *time.Time `json:"responded_at,omitempty"`
}

type SubmitterParticipant struct {
	SubmitterID     string     `json:"submitter_id"`
	FirstName       string     `json:"first_name"`
	LastName        string     `json:"last_name"`
	Department      string     `json:"department"`
	Response        string     `json:"response"`
	Attended        *bool      `json:"attended"`
	ProposedStartAt *time.Time `json:"proposed_start_at,omitempty"`
	ProposedEndAt   *time.Time `json:"proposed_end_at,omitempty"`
	ResponseComment string     `json:"response_comment,omitempty"`
	RespondedAt     *time.Time `json:"responded_at,omitempty"`
}

type ExternalParticipant struct {
	ID        string `json:"id"`
	Attended  *bool  `json:"attended"`
	Company   string `json:"company"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Contact   string `json:"contact"`
}

type MeetingResultInput struct {
	Outcome    *string           `json:"outcome"`
	Attendance []AttendanceInput `json:"attendance"`
}

type AttendanceInput struct {
	ParticipantType string `json:"participant_type"`
	ParticipantID   string `json:"participant_id"`
	Attended        bool   `json:"attended"`
}

type Meeting struct {
	ID                    string                 `json:"id"`
	Title                 string                 `json:"title"`
	Purpose               string                 `json:"purpose"`
	Description           string                 `json:"description"`
	LocationType          string                 `json:"location_type"`
	LocationDetails       string                 `json:"location_details"`
	StartsAt              time.Time              `json:"starts_at"`
	EndsAt                time.Time              `json:"ends_at"`
	Status                string                 `json:"status"`
	CreatedBy             string                 `json:"created_by"`
	CreatedBySubmitter    string                 `json:"created_by_submitter,omitempty"`
	CreatedAt             time.Time              `json:"created_at"`
	UpdatedAt             time.Time              `json:"updated_at"`
	IsParticipant         bool                   `json:"is_participant"`
	Outcome               string                 `json:"outcome"`
	InternalParticipants  []InternalParticipant  `json:"internal_participants"`
	SubmitterParticipants []SubmitterParticipant `json:"submitter_participants"`
	ExternalParticipants  []ExternalParticipant  `json:"external_participants"`
}

type SubmitterOption struct {
	ID         string `json:"id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Department string `json:"department"`
}

type PublicMeeting struct {
	IsOrganizer           bool                   `json:"is_organizer"`
	CreatedBy             string                 `json:"created_by"`
	CreatedBySubmitter    string                 `json:"created_by_submitter,omitempty"`
	InternalParticipants  []InternalParticipant  `json:"internal_participants"`
	SubmitterParticipants []SubmitterParticipant `json:"submitter_participants"`
	ExternalParticipants  []ExternalParticipant  `json:"external_participants"`
	ID                    string                 `json:"id"`
	Title                 string                 `json:"title"`
	Purpose               string                 `json:"purpose"`
	Description           string                 `json:"description"`
	LocationType          string                 `json:"location_type"`
	LocationDetails       string                 `json:"location_details"`
	StartsAt              time.Time              `json:"starts_at"`
	EndsAt                time.Time              `json:"ends_at"`
	Status                string                 `json:"status"`
	Outcome               string                 `json:"outcome"`
	MyResponse            string                 `json:"my_response"`
	ProposedStartAt       *time.Time             `json:"proposed_start_at,omitempty"`
	ProposedEndAt         *time.Time             `json:"proposed_end_at,omitempty"`
	ResponseComment       string                 `json:"response_comment,omitempty"`
	RespondedAt           *time.Time             `json:"responded_at,omitempty"`
}

type PublicDirectory struct {
	Internal   []SubmitterOption `json:"internal"`
	Submitters []SubmitterOption `json:"submitters"`
}

// ScheduleConflict описывает первую найденную занятую встречу.
type ScheduleConflict struct {
	Title       string    `json:"title"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Participant string    `json:"participant"`
}

func (c *ScheduleConflict) Error() string { return "пересечение встреч" }
