package tasks

import (
	"context"
	"testing"
	"time"
)

func TestParseDate(t *testing.T) {
	date, err := ParseDate("2026-12-14")
	if err != nil || date == nil || date.Format("2006-01-02") != "2026-12-14" {
		t.Fatalf("unexpected date result: %v %v", date, err)
	}
	if _, err := ParseDate("14.12.2026"); err == nil {
		t.Fatal("invalid date format was accepted")
	}
}

func TestValidationDefaultsAndLimits(t *testing.T) {
	s := NewService(nil)
	_, err := s.Create(context.Background(), "user-id", CreateInput{Title: "   "})
	if err == nil {
		t.Fatal("empty title must be rejected")
	}
	_, err = s.List(context.Background(), "user-id", "user", Filter{Limit: 1000})
	if err == nil {
		t.Fatal("oversized page must be rejected")
	}
	if !validDateRange(nil, nil) || validDateRange(ptrDate("2026-12-15"), ptrDate("2026-12-14")) {
		t.Fatal("date range validation is incorrect")
	}
}

func ptrDate(value string) *time.Time {
	date, _ := time.Parse("2006-01-02", value)
	return &date
}


func TestCanTransition(t *testing.T) {
	allowed := [][2]string{{"planned","in_progress"},{"in_progress","planned"},{"in_progress","testing"},{"testing","successful"},{"successful","in_progress"}}
	for _, pair := range allowed {
		if !CanTransition(pair[0],pair[1]) { t.Fatalf("transition %s -> %s should be allowed",pair[0],pair[1]) }
	}
	forbidden := [][2]string{{"planned","successful"},{"successful","testing"},{"not_relevant","in_progress"}}
	for _, pair := range forbidden {
		if CanTransition(pair[0],pair[1]) { t.Fatalf("transition %s -> %s should be forbidden",pair[0],pair[1]) }
	}
}


func TestUpdateRejectsInvalidAssigneeIDs(t *testing.T) {
	s := NewService(nil)
	_, err := s.Update(context.Background(), "actor", "user", "123e4567-e89b-12d3-a456-426614174000", UpdateInput{
		RemoveAssigneeIDs: []string{"not-a-uuid"},
	})
	if err != ErrInvalidInput { t.Fatalf("expected ErrInvalidInput, got %v", err) }
}

func TestUpdateRejectsAddRemoveOverlap(t *testing.T) {
	s := NewService(nil)
	id := "123e4567-e89b-12d3-a456-426614174000"
	_, err := s.Update(context.Background(), "actor", "user", id, UpdateInput{
		AddAssigneeIDs: []string{id},
		RemoveAssigneeIDs: []string{id},
	})
	if err != ErrInvalidInput { t.Fatalf("expected ErrInvalidInput, got %v", err) }
}

func TestListRejectsInvalidReportFilters(t *testing.T) {
	s := NewService(nil)
	if _, err := s.List(context.Background(), "actor", "user", Filter{CreatedBy: "not-a-uuid"}); err != ErrInvalidInput {
		t.Fatalf("invalid created_by must be rejected, got %v", err)
	}
	if _, err := s.List(context.Background(), "actor", "user", Filter{
		CreatedFrom: ptrDate("2026-12-20"), CreatedTo: ptrDate("2026-12-10"),
	}); err != ErrInvalidInput {
		t.Fatalf("reversed created date range must be rejected, got %v", err)
	}
}

func TestCreateRejectsInvalidHelpdeskRequestIDs(t *testing.T) {
	s := NewService(nil)
	_, err := s.Create(context.Background(), "actor", CreateInput{
		Title: "Новая задача",
		HelpdeskRequestIDs: []string{"not-a-uuid"},
	})
	if err != ErrInvalidInput {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestUpdateRejectsInvalidHelpdeskRequestIDs(t *testing.T) {
	s := NewService(nil)
	_, err := s.Update(context.Background(), "actor", "admin", "123e4567-e89b-12d3-a456-426614174000", UpdateInput{
		AddHelpdeskRequestIDs: []string{"not-a-uuid"},
	})
	if err != ErrInvalidInput {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}
