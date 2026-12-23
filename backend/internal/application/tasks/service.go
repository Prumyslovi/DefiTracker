package tasks

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"defitracker/internal/domain"
)

var (
	ErrNotFound       = errors.New("task not found")
	ErrForbidden      = errors.New("forbidden")
	ErrInvalidInput   = errors.New("invalid input")
	ErrInvalidTransition = errors.New("invalid task status transition")
	ErrReasonRequired = errors.New("reason is required")
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, actorID string, in CreateInput) (*Task, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || len([]rune(in.Title)) > 255 || len(in.Description) > 50000 {
		return nil, ErrInvalidInput
	}
	in.Priority = strings.TrimSpace(in.Priority)
	if in.Priority == "" {
		in.Priority = "normal"
	}
	if !validPriority(in.Priority) || !validDateRange(in.PlannedStartDate, in.PlannedDueDate) || len(in.AssigneeIDs) > 100 || len(in.HelpdeskRequestIDs) > 100 {
		return nil, ErrInvalidInput
	}
	in.AssigneeIDs = uniqueStrings(in.AssigneeIDs)
	for _, id := range in.AssigneeIDs { if !domain.ValidUUID(id) { return nil, ErrInvalidInput } }
	in.HelpdeskRequestIDs = uniqueStrings(in.HelpdeskRequestIDs)
	for _, id := range in.HelpdeskRequestIDs { if !domain.ValidUUID(id) { return nil, ErrInvalidInput } }
	return s.repo.Create(ctx, actorID, in)
}

func (s *Service) List(ctx context.Context, actorID, role string, filter Filter) (*Page, error) {
	if filter.Limit == 0 {
		filter.Limit = 25
	}
	if filter.Limit < 1 || filter.Limit > 100 || len(filter.Search) > 200 {
		return nil, ErrInvalidInput
	}
	if filter.Status != "" && !validStatus(filter.Status) {
		return nil, ErrInvalidInput
	}
	if filter.Priority != "" && !validPriority(filter.Priority) {
		return nil, ErrInvalidInput
	}
	if filter.AssignedTo != "" && !domain.ValidUUID(filter.AssignedTo) { return nil, ErrInvalidInput }
	if filter.CreatedBy != "" && !domain.ValidUUID(filter.CreatedBy) { return nil, ErrInvalidInput }
	if !validDateRange(filter.CreatedFrom, filter.CreatedTo) { return nil, ErrInvalidInput }
	if filter.Type != "" && filter.Type != "standard" && filter.Type != "regular" {
		return nil, ErrInvalidInput
	}
	return s.repo.List(ctx, actorID, role == "admin", filter)
}

func (s *Service) Get(ctx context.Context, actorID, role, taskID string) (*Task, error) {
	if !domain.ValidUUID(taskID) { return nil, ErrInvalidInput }
	return s.repo.Get(ctx, actorID, role == "admin", taskID)
}

func (s *Service) Update(ctx context.Context, actorID, role, taskID string, in UpdateInput) (*Task, error) {
	if !domain.ValidUUID(taskID) { return nil, ErrInvalidInput }
	if in.Title != nil {
		value := strings.TrimSpace(*in.Title)
		if value == "" || len([]rune(value)) > 255 {
			return nil, ErrInvalidInput
		}
		in.Title = &value
	}
	if in.Description != nil && len(*in.Description) > 50000 {
		return nil, ErrInvalidInput
	}
	if in.Priority != nil && !validPriority(*in.Priority) {
		return nil, ErrInvalidInput
	}
	if len(in.AddAssigneeIDs) > 100 || len(in.RemoveAssigneeIDs) > 100 || len(in.AddHelpdeskRequestIDs) > 100 {
		return nil, ErrInvalidInput
	}
	in.AddAssigneeIDs = uniqueStrings(in.AddAssigneeIDs)
	in.RemoveAssigneeIDs = uniqueStrings(in.RemoveAssigneeIDs)
	in.AddHelpdeskRequestIDs = uniqueStrings(in.AddHelpdeskRequestIDs)
	for _, id := range in.AddHelpdeskRequestIDs { if !domain.ValidUUID(id) { return nil, ErrInvalidInput } }
	for _, id := range append(append([]string{}, in.AddAssigneeIDs...), in.RemoveAssigneeIDs...) {
		if !domain.ValidUUID(id) { return nil, ErrInvalidInput }
	}
	added := make(map[string]bool, len(in.AddAssigneeIDs))
	for _, id := range in.AddAssigneeIDs { added[id] = true }
	for _, id := range in.RemoveAssigneeIDs { if added[id] { return nil, ErrInvalidInput } }
	if in.PlannedStartDate != nil && in.PlannedDueDate != nil &&
		!validDateRange(*in.PlannedStartDate, *in.PlannedDueDate) {
		return nil, ErrInvalidInput
	}
	return s.repo.Update(ctx, actorID, role == "admin", taskID, in)
}

func (s *Service) Transition(ctx context.Context, actorID, role, taskID, nextStatus, reason string) (*Task, error) {
	nextStatus = strings.TrimSpace(nextStatus)
	reason = strings.TrimSpace(reason)
	if !domain.ValidUUID(taskID) || !validStatus(nextStatus) || len(reason) > 2000 { return nil, ErrInvalidInput }
	current, err := s.repo.Get(ctx, actorID, role == "admin", taskID)
	if err != nil { return nil, err }
	if current.Status == nextStatus { return current, nil }
	if !CanTransition(current.Status, nextStatus) { return nil, ErrInvalidTransition }
	if (nextStatus == "not_relevant" || current.Status == "successful") && reason == "" { return nil, ErrReasonRequired }
	return s.repo.Transition(ctx, actorID, role == "admin", taskID, nextStatus, reason)
}

func (s *Service) Archive(ctx context.Context, actorID, role, taskID string, archived bool) error {
	if !domain.ValidUUID(taskID) { return ErrInvalidInput }
	return s.repo.Archive(ctx, actorID, role == "admin", taskID, archived)
}

func (s *Service) History(ctx context.Context, actorID, role, taskID string, limit int, cursor string) (*HistoryPage, error) {
	if !domain.ValidUUID(taskID) { return nil, ErrInvalidInput }
	if limit == 0 {
		limit = 50
	}
	if limit < 1 || limit > 100 {
		return nil, ErrInvalidInput
	}
	return s.repo.History(ctx, actorID, role == "admin", taskID, limit, cursor)
}

func (s *Service) ListComments(ctx context.Context, actorID, role, taskID string, limit int, cursor string) (*CommentPage, error) {
	if !domain.ValidUUID(taskID) { return nil, ErrInvalidInput }
	if limit == 0 {
		limit = 50
	}
	if limit < 1 || limit > 100 {
		return nil, ErrInvalidInput
	}
	return s.repo.ListComments(ctx, actorID, role == "admin", taskID, limit, cursor)
}

func (s *Service) AddComment(ctx context.Context, actorID, role, taskID, content string) (*Comment, error) {
	if !domain.ValidUUID(taskID) { return nil, ErrInvalidInput }
	content = strings.TrimSpace(content)
	if content == "" || len(content) > 10000 {
		return nil, ErrInvalidInput
	}
	return s.repo.AddComment(ctx, actorID, role == "admin", taskID, content)
}

func (s *Service) EditComment(ctx context.Context, actorID, role, commentID, content string) (*Comment, error) {
	if !domain.ValidUUID(commentID) { return nil, ErrInvalidInput }
	content = strings.TrimSpace(content)
	if content == "" || len(content) > 10000 {
		return nil, ErrInvalidInput
	}
	return s.repo.EditComment(ctx, actorID, role == "admin", commentID, content)
}

func validStatus(value string) bool {
	switch value {
	case "planned", "in_progress", "reassessment", "testing", "successful", "not_relevant":
		return true
	default:
		return false
	}
}

func validPriority(value string) bool {
	switch value {
	case "undefined", "low", "normal", "high", "critical":
		return true
	default:
		return false
	}
}

func validDateRange(start, due *time.Time) bool {
	return start == nil || due == nil || !due.Before(*start)
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func ParseDate(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, fmt.Errorf("%w: date must use YYYY-MM-DD", ErrInvalidInput)
	}
	return &date, nil
}


// CanTransition описывает допустимые переходы между статусами.
func CanTransition(from, to string) bool {
	switch from {
	case "planned": return to == "in_progress" || to == "not_relevant"
	case "in_progress": return to == "planned" || to == "reassessment" || to == "testing" || to == "not_relevant"
	case "reassessment": return to == "in_progress" || to == "testing" || to == "not_relevant"
	case "testing": return to == "in_progress" || to == "reassessment" || to == "successful" || to == "not_relevant"
	case "successful": return to == "in_progress"
	default: return false
	}
}

func (s *Service) HistoryReport(ctx context.Context, actorID, role string, filter HistoryReportFilter) (*HistoryReportPage, error) {
 if filter.Limit == 0 { filter.Limit = 50 }
 if filter.Limit < 1 || filter.Limit > 100 { return nil, ErrInvalidInput }
 if filter.ActorID != "" && !domain.ValidUUID(filter.ActorID) { return nil, ErrInvalidInput }
 if filter.TaskID != "" && !domain.ValidUUID(filter.TaskID) { return nil, ErrInvalidInput }
 if !validDateRange(filter.From, filter.To) { return nil, ErrInvalidInput }
 if filter.EventType != "" && !validHistoryEventType(filter.EventType) { return nil, ErrInvalidInput }
 return s.repo.HistoryReport(ctx, actorID, role == "admin", filter)
}
func validHistoryEventType(value string) bool {
 switch value {
 case "created","updated","status_changed","archived","unarchived","comment_added","comment_edited":
  return true
 default:
  return false
 }
}
