package tasks

import (
	"context"
	"time"
)

type Repository interface {
	Create(ctx context.Context, actorID string, input CreateInput) (*Task, error)
	List(ctx context.Context, actorID string, isAdmin bool, filter Filter) (*Page, error)
	Get(ctx context.Context, actorID string, isAdmin bool, taskID string) (*Task, error)
	Update(ctx context.Context, actorID string, isAdmin bool, taskID string, input UpdateInput) (*Task, error)
	Transition(ctx context.Context, actorID string, isAdmin bool, taskID, nextStatus, reason string) (*Task, error)
	Archive(ctx context.Context, actorID string, isAdmin bool, taskID string, archived bool) error
	History(ctx context.Context, actorID string, isAdmin bool, taskID string, limit int, cursor string) (*HistoryPage, error)
	ListComments(ctx context.Context, actorID string, isAdmin bool, taskID string, limit int, cursor string) (*CommentPage, error)
	HistoryReport(ctx context.Context, actorID string, isAdmin bool, filter HistoryReportFilter) (*HistoryReportPage, error)
	AddComment(ctx context.Context, actorID string, isAdmin bool, taskID, content string) (*Comment, error)
	EditComment(ctx context.Context, actorID string, isAdmin bool, commentID, content string) (*Comment, error)
}

type DateParser func(string) (*time.Time, error)
