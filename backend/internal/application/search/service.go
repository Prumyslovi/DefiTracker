package search

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrInvalidQuery = errors.New("invalid search query")

type Result struct {
	ID string `json:"id"`
	Type string `json:"type"`
	Title string `json:"title"`
	Subtitle string `json:"subtitle"`
	TaskID string `json:"task_id,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Repository interface {
	Search(ctx context.Context, actorID string, isAdmin bool, query string, limit int) ([]Result, error)
}

type Service struct { repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

// Search проверяет длину запроса и ограничивает количество результатов.
func (s *Service) Search(ctx context.Context, actorID, role, query string) ([]Result, error) {
	query = strings.TrimSpace(query)
	if !utf8.ValidString(query) || utf8.RuneCountInString(query) < 2 || utf8.RuneCountInString(query) > 100 {
		return nil, ErrInvalidQuery
	}
	return s.repo.Search(ctx, actorID, role == "admin", query, 30)
}
