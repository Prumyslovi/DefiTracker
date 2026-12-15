package analytics

import (
	"context"
	"errors"
	"time"
)

var ErrInvalidPeriod=errors.New("invalid analytics period")

type Service struct{repo Repository}
func NewService(repo Repository)*Service{return &Service{repo:repo}}

func(s *Service)Dashboard(ctx context.Context,userID,role string,from,to time.Time)(*Dashboard,error){
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil { return nil, err }
	now := time.Now().In(loc)
	if to.IsZero() { to = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc) }
	if from.IsZero() { from = to.AddDate(0, 0, -29) }
	from = time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, loc)
	to = time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, loc)
	if to.Before(from)||to.Sub(from)>366*24*time.Hour{return nil,ErrInvalidPeriod}
	return s.repo.Dashboard(ctx,userID,role=="admin",from,to)
}
