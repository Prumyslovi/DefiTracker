package notifications

import "context"

type Repository interface {
	List(ctx context.Context,userID string,filter Filter)(*Page,error)
	MarkRead(ctx context.Context,userID,notificationID string)error
	MarkAllRead(ctx context.Context,userID string)(int64,error)
	GenerateDeadlineReminders(ctx context.Context)(int64,error)
}
