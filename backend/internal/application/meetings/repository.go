package meetings

import (
	"context"
	"time"
)

type Repository interface {
	Create(context.Context, string, CreateInput) (*Meeting, error)
	CreatePublic(context.Context, string, CreateInput) (*Meeting, error)
	PublicDirectory(context.Context, string) (*PublicDirectory, error)
	ResolvePublicActor(context.Context, string) (string, error)
	List(context.Context, string) ([]Meeting, error)
	PublicList(context.Context, string) ([]PublicMeeting, error)
	ListSubmitters(context.Context) ([]SubmitterOption, error)
	RespondInternal(context.Context, string, string, ResponseInput) error
	RespondSubmitter(context.Context, string, string, ResponseInput) error
	AcceptProposal(context.Context, string, string, string, string) error
	Reschedule(context.Context, string, string, time.Time, time.Time) error
	SaveOutcome(context.Context, string, string, string) error
	SaveAttendance(context.Context, string, string, AttendanceInput) error
	SaveResult(context.Context, string, string, MeetingResultInput) error
}
