package search

import (
	"context"
	"testing"
)

type searchRepositoryStub struct { called bool; query string; limit int }

func (s *searchRepositoryStub) Search(_ context.Context, _ string, _ bool, query string, limit int) ([]Result, error) {
	s.called, s.query, s.limit = true, query, limit
	return []Result{}, nil
}

func TestSearchValidatesQueryBeforeDatabaseAccess(t *testing.T) {
	repo := &searchRepositoryStub{}
	service := NewService(repo)
	for _, query := range []string{"", " ", "a", string(make([]byte, 101))} {
		if _, err := service.Search(context.Background(), "user-id", "user", query); err == nil {
			t.Fatalf("ожидалась ошибка для запроса длиной %d", len(query))
		}
	}
	if repo.called { t.Fatal("база данных не должна вызываться для короткого запроса") }
}

func TestSearchTrimsQueryAndUsesFixedLimit(t *testing.T) {
	repo := &searchRepositoryStub{}
	service := NewService(repo)
	if _, err := service.Search(context.Background(), "user-id", "admin", "  сервер  "); err != nil { t.Fatal(err) }
	if !repo.called || repo.query != "сервер" || repo.limit != 30 { t.Fatalf("неожиданные параметры поиска: %+v", repo) }
}
