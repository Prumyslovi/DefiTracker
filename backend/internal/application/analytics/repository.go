package analytics

import (
	"context"
	"time"
)

type Repository interface {
	Dashboard(ctx context.Context,userID string,isAdmin bool,assignedTo string,from,to time.Time)(*Dashboard,error)
}
