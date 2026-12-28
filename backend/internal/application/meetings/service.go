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
	ErrNotFound = errors.New("meeting not found")
	ErrConflict = errors.New("meeting response conflict")
	ErrForbidden = errors.New("only the meeting organizer can approve a reschedule")
)

type Service struct { repo Repository }
func NewService(repo Repository)*Service{return &Service{repo:repo}}

func(s *Service)Create(ctx context.Context,actor string,in CreateInput)(*Meeting,error){
	in.Title=strings.TrimSpace(in.Title)
	in.Purpose=strings.TrimSpace(in.Purpose)
	if !domain.ValidUUID(actor)||in.Title==""||len(in.Title)>255||len(in.Purpose)>5000||len(in.Description)>50000{return nil,ErrInvalidInput}
	if in.StartsAt.IsZero()||in.EndsAt.IsZero()||!in.StartsAt.After(time.Now())||!in.EndsAt.After(in.StartsAt)||in.EndsAt.Sub(in.StartsAt)>24*time.Hour{return nil,ErrInvalidInput}
	internal:=make([]string,0,len(in.InternalParticipantIDs)+1)
	seen:=map[string]bool{}
	for _,id:=range append(in.InternalParticipantIDs,actor){
		if !domain.ValidUUID(id){return nil,ErrInvalidInput}
		if !seen[id]{seen[id]=true;internal=append(internal,id)}
	}
	in.InternalParticipantIDs=internal
	submitters:=make([]string,0,len(in.SubmitterIDs))
	seen=map[string]bool{}
	for _,id:=range in.SubmitterIDs{if !domain.ValidUUID(id){return nil,ErrInvalidInput};if !seen[id]{seen[id]=true;submitters=append(submitters,id)}}
	in.SubmitterIDs=submitters
	if len(in.ExternalParticipants)>100{return nil,ErrInvalidInput}
	for i:=range in.ExternalParticipants{
		p:=&in.ExternalParticipants[i]
		p.Company=strings.TrimSpace(p.Company);p.FirstName=strings.TrimSpace(p.FirstName);p.LastName=strings.TrimSpace(p.LastName);p.Contact=strings.TrimSpace(p.Contact)
		if p.FirstName==""||p.LastName==""||len(p.Company)>255||len(p.FirstName)>100||len(p.LastName)>100||len(p.Contact)>500{return nil,ErrInvalidInput}
	}
	return s.repo.Create(ctx,actor,in)
}

func validateResponse(in ResponseInput)error{
	if in.Response!="attending"&&in.Response!="not_attending"&&in.Response!="time_proposed"{return ErrInvalidInput}
	in.Comment=strings.TrimSpace(in.Comment)
	if len(in.Comment)>2000{return ErrInvalidInput}
	if in.Response=="time_proposed"{
		if in.ProposedStartAt==nil||in.ProposedEndAt==nil||!in.ProposedStartAt.After(time.Now())||!in.ProposedEndAt.After(*in.ProposedStartAt)||in.ProposedEndAt.Sub(*in.ProposedStartAt)>24*time.Hour{return ErrInvalidInput}
	}else if in.ProposedStartAt!=nil||in.ProposedEndAt!=nil{return ErrInvalidInput}
	return nil
}
func(s *Service)RespondInternal(ctx context.Context,userID,meetingID string,in ResponseInput)error{
	if !domain.ValidUUID(userID)||!domain.ValidUUID(meetingID){return ErrInvalidInput}
	in.Comment=strings.TrimSpace(in.Comment)
	if err:=validateResponse(in);err!=nil{return err}
	return s.repo.RespondInternal(ctx,userID,meetingID,in)
}
func(s *Service)SaveAttendance(ctx context.Context,actorID,meetingID string,in AttendanceInput)error{
	if !domain.ValidUUID(actorID)||!domain.ValidUUID(meetingID)||!domain.ValidUUID(in.ParticipantID)||(in.ParticipantType!="internal"&&in.ParticipantType!="submitter"&&in.ParticipantType!="external"){return ErrInvalidInput}
	return s.repo.SaveAttendance(ctx,actorID,meetingID,in)
}

func(s *Service)List(ctx context.Context,userID string)([]Meeting,error){
	if !domain.ValidUUID(userID){return nil,ErrInvalidInput}
	return s.repo.List(ctx,userID)
}

func(s *Service)PublicList(ctx context.Context,tokenHash string)([]PublicMeeting,error){
	if len(tokenHash)!=64{return nil,ErrInvalidInput}
	return s.repo.PublicList(ctx,tokenHash)
}
func(s *Service)RespondSubmitter(ctx context.Context,tokenHash,meetingID string,in ResponseInput)error{
	if len(tokenHash)!=64||!domain.ValidUUID(meetingID){return ErrInvalidInput}
	in.Comment=strings.TrimSpace(in.Comment)
	if err:=validateResponse(in);err!=nil{return err}
	return s.repo.RespondSubmitter(ctx,tokenHash,meetingID,in)
}

func(s *Service)ListSubmitters(ctx context.Context)([]SubmitterOption,error){return s.repo.ListSubmitters(ctx)}

func(s *Service)AcceptProposal(ctx context.Context,actorID,meetingID,participantType,participantID string)error{
	if !domain.ValidUUID(actorID)||!domain.ValidUUID(meetingID)||!domain.ValidUUID(participantID)||(participantType!="internal"&&participantType!="submitter"){return ErrInvalidInput}
	return s.repo.AcceptProposal(ctx,actorID,meetingID,participantType,participantID)
}

func(s *Service)Reschedule(ctx context.Context,actorID,meetingID string,startsAt,endsAt time.Time)error{
	if !domain.ValidUUID(actorID)||!domain.ValidUUID(meetingID)||startsAt.IsZero()||endsAt.IsZero()||!startsAt.After(time.Now())||!endsAt.After(startsAt)||endsAt.Sub(startsAt)>24*time.Hour{return ErrInvalidInput}
	return s.repo.Reschedule(ctx,actorID,meetingID,startsAt,endsAt)
}

// SaveOutcome позволяет организатору заполнить или исправить итог только после окончания встречи.
func(s *Service)SaveOutcome(ctx context.Context,actorID,meetingID,outcome string)error{
	if !domain.ValidUUID(actorID)||!domain.ValidUUID(meetingID)||!utf8.ValidString(outcome)||strings.ContainsRune(outcome,'\x00')||utf8.RuneCountInString(outcome)>50000{return ErrInvalidInput}
	return s.repo.SaveOutcome(ctx,actorID,meetingID,strings.TrimSpace(outcome))
}
