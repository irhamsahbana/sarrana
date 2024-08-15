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
