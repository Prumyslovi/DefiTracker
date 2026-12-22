package recurrence

import (
	"context"
	"errors"
	"strings"
	"time"

	"defitracker/internal/domain"
)

var (
	ErrNotFound = errors.New("recurring series or occurrence not found")
	ErrForbidden = errors.New("forbidden")
	ErrInvalidInput = errors.New("invalid recurring task input")
	ErrOccurrenceNotReady = errors.New("occurrence is not completed")
)

type Service struct{ repo Repository }

func NewService(repo Repository)*Service{return &Service{repo:repo}}

func(s *Service)Create(ctx context.Context,actorID,role string,in CreateInput)(*Series,error){
	in.Title=strings.TrimSpace(in.Title)
	if in.Title==""||len([]rune(in.Title))>255||len(in.Description)>50000||
		in.IntervalValue<1||in.IntervalValue>365||!validUnit(in.IntervalUnit)||
		in.NextDueDate.IsZero()||in.ReminderDaysBefore<0||in.ReminderDaysBefore>30||len(in.AssigneeIDs)>100{return nil,ErrInvalidInput}
	if role!="admin"||strings.TrimSpace(in.ResponsibleID)==""{in.ResponsibleID=actorID}
	if !domain.ValidUUID(in.ResponsibleID) { return nil, ErrInvalidInput }
	loc,err:=time.LoadLocation("Europe/Moscow");if err!=nil{return nil,ErrInvalidInput};if in.NextDueDate.Format("2006-01-02")<time.Now().In(loc).Format("2006-01-02"){return nil,ErrInvalidInput}
	in.AssigneeIDs=unique(in.AssigneeIDs)
	for _, id := range in.AssigneeIDs { if !domain.ValidUUID(id) { return nil, ErrInvalidInput } }
	return s.repo.Create(ctx,actorID,in)
}

func(s *Service)Update(ctx context.Context,actorID,role,id string,in CreateInput)(*Series,error){
	if !domain.ValidUUID(id){return nil,ErrInvalidInput}
	if role!="admin" { in.ResponsibleID=actorID }
	if err:=validateInput(&in);err!=nil{return nil,err}
	return s.repo.Update(ctx,actorID,role=="admin",id,in)
}

func(s *Service)ListComments(ctx context.Context,actorID,role,seriesID string,limit int)([]Comment,error){
	if !domain.ValidUUID(seriesID){return nil,ErrInvalidInput};if limit==0{limit=50};if limit<1||limit>100{return nil,ErrInvalidInput}
	return s.repo.ListComments(ctx,actorID,role=="admin",seriesID,limit)
}
func(s *Service)AddComment(ctx context.Context,actorID,role,seriesID,content string)(*Comment,error){
	if !domain.ValidUUID(seriesID){return nil,ErrInvalidInput};content=strings.TrimSpace(content);if content==""||len([]rune(content))>10000{return nil,ErrInvalidInput}
	return s.repo.AddComment(ctx,actorID,role=="admin",seriesID,content)
}

func validateInput(in *CreateInput)error{
	in.Title=strings.TrimSpace(in.Title)
	if in.Title==""||len([]rune(in.Title))>255||len(in.Description)>50000||in.IntervalValue<1||in.IntervalValue>365||!validUnit(in.IntervalUnit)||in.NextDueDate.IsZero()||in.ReminderDaysBefore<0||in.ReminderDaysBefore>30||len(in.AssigneeIDs)>100{return ErrInvalidInput}
	loc,err:=time.LoadLocation("Europe/Moscow");if err!=nil{return ErrInvalidInput};if in.NextDueDate.Format("2006-01-02")<time.Now().In(loc).Format("2006-01-02"){return ErrInvalidInput}
	if strings.TrimSpace(in.ResponsibleID)==""||!domain.ValidUUID(in.ResponsibleID){return ErrInvalidInput}
	in.AssigneeIDs=unique(in.AssigneeIDs);for _,id:=range in.AssigneeIDs{if !domain.ValidUUID(id){return ErrInvalidInput}}
	return nil
}

func(s *Service)List(ctx context.Context,actorID,role string,limit int)([]Series,error){
	if limit==0{limit=50};if limit<1||limit>100{return nil,ErrInvalidInput}
	return s.repo.List(ctx,actorID,role=="admin",limit)
}

func(s *Service)UpdateStatus(ctx context.Context,actorID,role,id,status string)(*Series,error){
	if !domain.ValidUUID(id) { return nil, ErrInvalidInput }
	if status!="active"&&status!="paused"&&status!="stopped"{return nil,ErrInvalidInput}
	return s.repo.UpdateStatus(ctx,actorID,role=="admin",id,status)
}

func(s *Service)DecideContinuation(ctx context.Context,actorID,role,id,decision string)error{
	if !domain.ValidUUID(id) { return ErrInvalidInput }
	if decision!="continued"&&decision!="skipped"{return ErrInvalidInput}
	return s.repo.DecideContinuation(ctx,actorID,role=="admin",id,decision)
}

func(s *Service)ListOccurrences(ctx context.Context,actorID,role,seriesID string,limit int)([]Occurrence,error){
	if !domain.ValidUUID(seriesID) { return nil, ErrInvalidInput }
	if limit==0{limit=50};if limit<1||limit>100{return nil,ErrInvalidInput}
	return s.repo.ListOccurrences(ctx,actorID,role=="admin",seriesID,limit)
}

func(s *Service)ProcessDue(ctx context.Context)(int,error){return s.repo.ProcessDue(ctx,100)}

func validUnit(v string)bool{return v=="day"||v=="week"||v=="month"||v=="year"}
func unique(values []string)[]string{
	seen:=map[string]bool{};out:=make([]string,0,len(values))
	for _,v:=range values{v=strings.TrimSpace(v);if v!=""&&!seen[v]{seen[v]=true;out=append(out,v)}}
	return out
}

// NextDueDate вычисляет следующий срок, не перенося конец месяца на следующий месяц.
func NextDueDate(date time.Time, value int, unit string) time.Time {
	switch unit {
	case "day":
		return date.AddDate(0, 0, value)
	case "week":
		return date.AddDate(0, 0, value*7)
	case "month":
		return addCalendarMonths(date, value)
	case "year":
		return addCalendarMonths(date, value*12)
	default:
		return date
	}
}

func addCalendarMonths(date time.Time, months int) time.Time {
	first := time.Date(date.Year(), date.Month(), 1, date.Hour(), date.Minute(), date.Second(), date.Nanosecond(), date.Location())
	target := first.AddDate(0, months, 0)
	sourceLastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, date.Location()).Day()
	lastDay := time.Date(target.Year(), target.Month()+1, 0, 0, 0, 0, 0, date.Location()).Day()
	day := date.Day()
	if day == sourceLastDay || day > lastDay { day = lastDay }
	return time.Date(target.Year(), target.Month(), day, date.Hour(), date.Minute(), date.Second(), date.Nanosecond(), date.Location())
}

func nextDue(date time.Time,value int,unit string)time.Time {
	return NextDueDate(date, value, unit)
}
