package service

import (
	"codebase-app/internal/module/message/entity"
	"codebase-app/internal/module/message/ports"
	"context"
)

var _ ports.MessageService = &msgService{}

type msgService struct {
	repo ports.MessageRepository
}

func NewMessageService(repo ports.MessageRepository) *msgService {
	return &msgService{
		repo: repo,
	}
}

func (s *msgService) GetMessages(ctx context.Context, req *entity.MessagesRequest) (entity.MessagesResponse, error) {
	return s.repo.GetMessages(ctx, req)
}

func (s *msgService) CreateDirectMessage(ctx context.Context, req *entity.CreateDirectMessageReq) (entity.CreateDirectMessageResp, error) {
	return s.repo.CreateDirectMessage(ctx, req)
}

func (s *msgService) GetDirectMessages(ctx context.Context, req *entity.DirectMessagesReq) (entity.DirectMessagesResp, error) {
	return s.repo.GetDirectMessages(ctx, req)
}

func (s *msgService) GetDirectMessage(ctx context.Context, req *entity.DirectMessageDetailReq) (entity.DirectMessageDetailResp, error) {
	return s.repo.GetDirectMessage(ctx, req)
}

func (s *msgService) GetDirectConversations(ctx context.Context, req *entity.DirectConversationsReq) (entity.DirectConversationsResp, error) {
	return s.repo.GetDirectConversations(ctx, req)
}

func (s *msgService) UnreadDirectMessageCounters(ctx context.Context, req *entity.UnreadDirectMessageCountersReq) (entity.UnreadDirectMessageCountersResp, error) {
	return s.repo.UnreadDirectMessageCounters(ctx, req)
}

func (s *msgService) MessageAnalytics(ctx context.Context, req *entity.MessageAnalyticsReq) error {
	return s.repo.MessageAnalytics(ctx, req)
}
