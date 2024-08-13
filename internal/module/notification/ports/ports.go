package ports

import (
	"codebase-app/internal/module/notification/entity"
	"context"
)

type NotificationRepository interface {
	GetNotifications(ctx context.Context, req *entity.GetNotificationsRequest) (entity.GetNotificationsResponse, error)
	MarkAllAsRead(ctx context.Context, req *entity.MarkAllAsReadRequest) error
	UnreadNotifCounter(ctx context.Context, userId string) (int, error)
	AddFCMToken(ctx context.Context, req *entity.AddFCMTokenRequest) error
}

type NotificationService interface {
	GetNotifications(ctx context.Context, req *entity.GetNotificationsRequest) (entity.GetNotificationsResponse, error)
	MarkAllAsRead(ctx context.Context, req *entity.MarkAllAsReadRequest) error
	UnreadNotifCounter(ctx context.Context, userId string) (int, error)
	AddFCMToken(ctx context.Context, req *entity.AddFCMTokenRequest) error
}
