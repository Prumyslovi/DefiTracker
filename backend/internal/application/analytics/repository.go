package analytics

import (
	"context"
	"time"
)

type Repository interface {
	Dashboard(ctx context.Context,assignedTo string,from,to time.Time)(*Dashboard,error)
}
