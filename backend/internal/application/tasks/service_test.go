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
	allowed := [][2]string{{"planned","in_progress"},{"in_progress","testing"},{"testing","successful"},{"successful","in_progress"}}
	for _, pair := range allowed {
		if !CanTransition(pair[0],pair[1]) { t.Fatalf("transition %s -> %s should be allowed",pair[0],pair[1]) }
	}
	forbidden := [][2]string{{"planned","successful"},{"successful","testing"},{"not_relevant","in_progress"}}
	for _, pair := range forbidden {
		if CanTransition(pair[0],pair[1]) { t.Fatalf("transition %s -> %s should be forbidden",pair[0],pair[1]) }
	}
}
