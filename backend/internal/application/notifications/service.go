package notifications

import (
	"context"
	"errors"

	"defitracker/internal/domain"
)

var (
	ErrInvalidInput=errors.New("invalid notification query")
	ErrNotFound=errors.New("notification not found")
)

type Service struct{repo Repository}
func NewService(repo Repository)*Service{return &Service{repo:repo}}

func(s *Service)List(ctx context.Context,userID string,filter Filter)(*Page,error){
	if filter.Limit==0{filter.Limit=50}
	if filter.Limit<1||filter.Limit>100{return nil,ErrInvalidInput}
	return s.repo.List(ctx,userID,filter)
}
func(s *Service)MarkRead(ctx context.Context,userID,id string)error{
	if !domain.ValidUUID(id) { return ErrInvalidInput }
	return s.repo.MarkRead(ctx,userID,id)
}
func(s *Service)MarkAllRead(ctx context.Context,userID string)(int64,error){return s.repo.MarkAllRead(ctx,userID)}
func(s *Service)GenerateDeadlineReminders(ctx context.Context)(int64,error){return s.repo.GenerateDeadlineReminders(ctx)}
