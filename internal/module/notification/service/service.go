package service

import (
	"codebase-app/internal/module/notification/entity"
	"codebase-app/internal/module/notification/ports"

	"context"
)

var _ ports.NotificationService = &NotifService{}

type NotifService struct {
	repo ports.NotificationRepository
}

func NewNotifService(repo ports.NotificationRepository) *NotifService {
	return &NotifService{
		repo: repo,
	}
}

func (s *NotifService) GetNotifications(ctx context.Context, req *entity.GetNotificationsRequest) (entity.GetNotificationsResponse, error) {
	return s.repo.GetNotifications(ctx, req)
}

func (s *NotifService) MarkAllAsRead(ctx context.Context, req *entity.MarkAllAsReadRequest) error {
	return s.repo.MarkAllAsRead(ctx, req)
}

func (s *NotifService) UnreadNotifCounter(ctx context.Context, userId string) (int, error) {
	return s.repo.UnreadNotifCounter(ctx, userId)
}

func (s *NotifService) AddFCMToken(ctx context.Context, req *entity.AddFCMTokenRequest) error {
	return s.repo.AddFCMToken(ctx, req)
}
