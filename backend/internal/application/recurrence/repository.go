package recurrence

import "context"

type Repository interface {
	Create(ctx context.Context, actorID string, input CreateInput) (*Series,error)
	Update(ctx context.Context, actorID string, isAdmin bool, id string, input CreateInput) (*Series,error)
	ListComments(ctx context.Context, actorID string, isAdmin bool, seriesID string, limit int) ([]Comment,error)
	AddComment(ctx context.Context, actorID string, isAdmin bool, seriesID, content string) (*Comment,error)
	List(ctx context.Context, actorID string, isAdmin bool, limit int) ([]Series,error)
	UpdateStatus(ctx context.Context, actorID string, isAdmin bool, id,status string) (*Series,error)
	DecideContinuation(ctx context.Context, actorID string, isAdmin bool, occurrenceID,decision string) error
	ListOccurrences(ctx context.Context, actorID string, isAdmin bool, seriesID string, limit int) ([]Occurrence,error)
	ProcessDue(ctx context.Context, limit int) (int,error)
}
