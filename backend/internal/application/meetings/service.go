package meetings

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"defitracker/internal/domain"
)

var (
	ErrInvalidInput = errors.New("invalid meeting input")
	ErrNotFound     = errors.New("meeting not found")
	ErrConflict     = errors.New("meeting response conflict")
	ErrForbidden    = errors.New("only the meeting organizer can approve a reschedule")
)

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, actor string, in CreateInput) (*Meeting, error) {
	if !domain.ValidUUID(actor) {
		return nil, ErrInvalidInput
	}
	if err := validateCreate(&in, actor); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, actor, in)
}

func (s *Service) CreatePublic(ctx context.Context, tokenHash string, in CreateInput) (*Meeting, error) {
	if len(tokenHash) != 64 {
		return nil, ErrInvalidInput
	}
	if err := validateCreate(&in, ""); err != nil {
		return nil, err
	}
	return s.repo.CreatePublic(ctx, tokenHash, in)
}

func validateCreate(in *CreateInput, actor string) error {
	in.Title = strings.TrimSpace(in.Title)
	in.Purpose = strings.TrimSpace(in.Purpose)
	in.LocationDetails = strings.TrimSpace(in.LocationDetails)
	switch in.LocationType {
	case "", "place", "call", "video":
	default:
		return ErrInvalidInput
	}
	if in.LocationType == "" && in.LocationDetails != "" {
		return ErrInvalidInput
	}
	if utf8.RuneCountInString(in.LocationDetails) > 1000 || strings.ContainsRune(in.LocationDetails, '\x00') {
		return ErrInvalidInput
	}
	if len(in.InternalParticipantIDs) > 100 || len(in.SubmitterIDs) > 100 {
		return ErrInvalidInput
	}
	if in.Title == "" || len(in.Title) > 255 || len(in.Purpose) > 5000 || len(in.Description) > 50000 {
		return ErrInvalidInput
	}
	if in.StartsAt.IsZero() || in.EndsAt.IsZero() || !in.StartsAt.After(time.Now()) || !in.EndsAt.After(in.StartsAt) || in.EndsAt.Sub(in.StartsAt) > 24*time.Hour {
		return ErrInvalidInput
	}
	internal := make([]string, 0, len(in.InternalParticipantIDs)+1)
	seen := map[string]bool{}
	if actor != "" {
		in.InternalParticipantIDs = append(in.InternalParticipantIDs, actor)
	}
	for _, id := range in.InternalParticipantIDs {
		if !domain.ValidUUID(id) {
			return ErrInvalidInput
		}
		if !seen[id] {
			seen[id] = true
			internal = append(internal, id)
		}
	}
	in.InternalParticipantIDs = internal
	submitters := make([]string, 0, len(in.SubmitterIDs))
	seen = map[string]bool{}
	for _, id := range in.SubmitterIDs {
		if !domain.ValidUUID(id) {
			return ErrInvalidInput
		}
		if !seen[id] {
			seen[id] = true
			submitters = append(submitters, id)
		}
	}
	in.SubmitterIDs = submitters
	if len(in.ExternalParticipants) > 100 {
		return ErrInvalidInput
	}
	for i := range in.ExternalParticipants {
		p := &in.ExternalParticipants[i]
		p.Company = strings.TrimSpace(p.Company)
		p.FirstName = strings.TrimSpace(p.FirstName)
		p.LastName = strings.TrimSpace(p.LastName)
		p.Contact = strings.TrimSpace(p.Contact)
		if p.FirstName == "" || p.LastName == "" || len(p.Company) > 255 || len(p.FirstName) > 100 || len(p.LastName) > 100 || len(p.Contact) > 500 {
			return ErrInvalidInput
		}
	}
	return nil
}

func validateResponse(in ResponseInput) error {
	if in.Response != "attending" && in.Response != "not_attending" && in.Response != "time_proposed" {
		return ErrInvalidInput
	}
	in.Comment = strings.TrimSpace(in.Comment)
	if len(in.Comment) > 2000 {
		return ErrInvalidInput
	}
	if in.Response == "time_proposed" {
		if in.ProposedStartAt == nil || in.ProposedEndAt == nil || !in.ProposedStartAt.After(time.Now()) || !in.ProposedEndAt.After(*in.ProposedStartAt) || in.ProposedEndAt.Sub(*in.ProposedStartAt) > 24*time.Hour {
			return ErrInvalidInput
		}
	} else if in.ProposedStartAt != nil || in.ProposedEndAt != nil {
		return ErrInvalidInput
	}
	return nil
}
func (s *Service) RespondInternal(ctx context.Context, userID, meetingID string, in ResponseInput) error {
	if !domain.ValidUUID(userID) || !domain.ValidUUID(meetingID) {
		return ErrInvalidInput
	}
	in.Comment = strings.TrimSpace(in.Comment)
	if err := validateResponse(in); err != nil {
		return err
	}
	return s.repo.RespondInternal(ctx, userID, meetingID, in)
}
func (s *Service) SaveAttendance(ctx context.Context, actorID, meetingID string, in AttendanceInput) error {
	if !domain.ValidUUID(actorID) || !domain.ValidUUID(meetingID) || !domain.ValidUUID(in.ParticipantID) || (in.ParticipantType != "internal" && in.ParticipantType != "submitter" && in.ParticipantType != "external") {
		return ErrInvalidInput
	}
	return s.repo.SaveAttendance(ctx, actorID, meetingID, in)
}

func (s *Service) List(ctx context.Context, userID string) ([]Meeting, error) {
	if !domain.ValidUUID(userID) {
		return nil, ErrInvalidInput
	}
	return s.repo.List(ctx, userID)
}

func (s *Service) PublicList(ctx context.Context, tokenHash string) ([]PublicMeeting, error) {
	if len(tokenHash) != 64 {
		return nil, ErrInvalidInput
	}
	return s.repo.PublicList(ctx, tokenHash)
}
func (s *Service) RespondSubmitter(ctx context.Context, tokenHash, meetingID string, in ResponseInput) error {
	if len(tokenHash) != 64 || !domain.ValidUUID(meetingID) {
		return ErrInvalidInput
	}
	in.Comment = strings.TrimSpace(in.Comment)
	if err := validateResponse(in); err != nil {
		return err
	}
	return s.repo.RespondSubmitter(ctx, tokenHash, meetingID, in)
}

func (s *Service) ListSubmitters(ctx context.Context) ([]SubmitterOption, error) {
	return s.repo.ListSubmitters(ctx)
}

func (s *Service) AcceptProposal(ctx context.Context, actorID, meetingID, participantType, participantID string) error {
	if !domain.ValidUUID(actorID) || !domain.ValidUUID(meetingID) || !domain.ValidUUID(participantID) || (participantType != "internal" && participantType != "submitter") {
		return ErrInvalidInput
	}
	return s.repo.AcceptProposal(ctx, actorID, meetingID, participantType, participantID)
}

func (s *Service) Reschedule(ctx context.Context, actorID, meetingID string, startsAt, endsAt time.Time) error {
	if !domain.ValidUUID(actorID) || !domain.ValidUUID(meetingID) || startsAt.IsZero() || endsAt.IsZero() || !startsAt.After(time.Now()) || !endsAt.After(startsAt) || endsAt.Sub(startsAt) > 24*time.Hour {
		return ErrInvalidInput
	}
	return s.repo.Reschedule(ctx, actorID, meetingID, startsAt, endsAt)
}

// SaveOutcome позволяет организатору заполнить или исправить итог только после окончания встречи.
func (s *Service) SaveOutcome(ctx context.Context, actorID, meetingID, outcome string) error {
	if !domain.ValidUUID(actorID) || !domain.ValidUUID(meetingID) || !utf8.ValidString(outcome) || strings.ContainsRune(outcome, '\x00') || utf8.RuneCountInString(outcome) > 50000 {
		return ErrInvalidInput
	}
	return s.repo.SaveOutcome(ctx, actorID, meetingID, strings.TrimSpace(outcome))
}

func (s *Service) PublicDirectory(ctx context.Context, token string) (*PublicDirectory, error) {
	if len(token) != 64 {
		return nil, ErrInvalidInput
	}
	return s.repo.PublicDirectory(ctx, token)
}

// В публичных действиях автор определяется только по действующей персональной ссылке.
func (s *Service) publicActor(ctx context.Context, token string) (string, error) {
	if len(token) != 64 {
		return "", ErrInvalidInput
	}
	id, err := s.repo.ResolvePublicActor(ctx, token)
	if err != nil {
		return "", err
	}
	return "submitter:" + id, nil
}
func (s *Service) PublicAttendance(ctx context.Context, token, id string, in AttendanceInput) error {
	if !domain.ValidUUID(id) || !domain.ValidUUID(in.ParticipantID) || (in.ParticipantType != "internal" && in.ParticipantType != "submitter" && in.ParticipantType != "external") {
		return ErrInvalidInput
	}
	actor, err := s.publicActor(ctx, token)
	if err != nil {
		return err
	}
	return s.repo.SaveAttendance(ctx, actor, id, in)
}
func (s *Service) PublicOutcome(ctx context.Context, token, id, outcome string) error {
	if !domain.ValidUUID(id) || !utf8.ValidString(outcome) || strings.ContainsRune(outcome, '\x00') || utf8.RuneCountInString(outcome) > 50000 {
		return ErrInvalidInput
	}
	actor, err := s.publicActor(ctx, token)
	if err != nil {
		return err
	}
	return s.repo.SaveOutcome(ctx, actor, id, strings.TrimSpace(outcome))
}
func (s *Service) PublicReschedule(ctx context.Context, token, id string, starts, ends time.Time) error {
	if !domain.ValidUUID(id) || !starts.After(time.Now()) || !ends.After(starts) || ends.Sub(starts) > 24*time.Hour {
		return ErrInvalidInput
	}
	actor, err := s.publicActor(ctx, token)
	if err != nil {
		return err
	}
	return s.repo.Reschedule(ctx, actor, id, starts, ends)
}
func (s *Service) PublicAcceptProposal(ctx context.Context, token, id, kind, participant string) error {
	if !domain.ValidUUID(id) || !domain.ValidUUID(participant) || (kind != "internal" && kind != "submitter") {
		return ErrInvalidInput
	}
	actor, err := s.publicActor(ctx, token)
	if err != nil {
		return err
	}
	return s.repo.AcceptProposal(ctx, actor, id, kind, participant)
}

// SaveResult проверяет итог и отметки до атомарного сохранения.
func (s *Service) SaveResult(ctx context.Context, actor, id string, in MeetingResultInput) error {
	if !domain.ValidUUID(id) || len(in.Attendance) > 1000 {
		return ErrInvalidInput
	}
	if in.Outcome != nil {
		if !utf8.ValidString(*in.Outcome) || strings.ContainsRune(*in.Outcome, '\x00') || utf8.RuneCountInString(*in.Outcome) > 50000 {
			return ErrInvalidInput
		}
		value := strings.TrimSpace(*in.Outcome)
		in.Outcome = &value
	}
	seen := map[string]bool{}
	for _, v := range in.Attendance {
		key := v.ParticipantType + ":" + v.ParticipantID
		if !domain.ValidUUID(v.ParticipantID) || (v.ParticipantType != "internal" && v.ParticipantType != "submitter" && v.ParticipantType != "external") || seen[key] {
			return ErrInvalidInput
		}
		seen[key] = true
	}
	return s.repo.SaveResult(ctx, actor, id, in)
}
func (s *Service) PublicResult(ctx context.Context, token, id string, in MeetingResultInput) error {
	actor, err := s.publicActor(ctx, token)
	if err != nil {
		return err
	}
	return s.SaveResult(ctx, actor, id, in)
}
