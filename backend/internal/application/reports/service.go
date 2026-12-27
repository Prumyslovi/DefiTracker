package reports

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"defitracker/internal/domain"
)

var (
	ErrInvalidInput = errors.New("invalid director report input")
	ErrContentTooLarge = errors.New("director report content is too large")
)

const MaxDirectorReportCharacters = 100000

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func parseMonth(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01", value)
	if err != nil || parsed.Year() < 1 || parsed.Year() > 9999 || parsed.Format("2006-01") != value {
		return time.Time{}, ErrInvalidInput
	}
	return parsed, nil
}

func (s *Service) Get(ctx context.Context, month string) (*DirectorReport, error) {
	parsed, err := parseMonth(month)
	if err != nil {
		return nil, err
	}
	return s.repo.GetDirectorReport(ctx, parsed)
}

func (s *Service) MonthlyTasks(ctx context.Context, month string) ([]MonthlyTask, error) {
	parsed, err := parseMonth(month)
	if err != nil { return nil, err }
	return s.repo.ListMonthlyCompletedTasks(ctx, parsed)
}

func (s *Service) Save(ctx context.Context, month, content, actorID string) (*DirectorReport, error) {
	parsed, err := parseMonth(month)
	if err != nil || !domain.ValidUUID(actorID) || !utf8.ValidString(content) || strings.ContainsRune(content, '\x00') {
		return nil, ErrInvalidInput
	}
	if utf8.RuneCountInString(content) > MaxDirectorReportCharacters {
		return nil, ErrContentTooLarge
	}
	return s.repo.SaveDirectorReport(ctx, parsed, content, actorID)
}
