package ports

import (
	"codebase-app/internal/module/message/entity"
	"context"
)

type MessageRepository interface {
	GetMessages(ctx context.Context, req *entity.MessagesRequest) (entity.MessagesResponse, error)

	CreateDirectMessage(ctx context.Context, req *entity.CreateDirectMessageReq) (entity.CreateDirectMessageResp, error)
}

type MessageService interface {
	GetMessages(ctx context.Context, req *entity.MessagesRequest) (entity.MessagesResponse, error)

	CreateDirectMessage(ctx context.Context, req *entity.CreateDirectMessageReq) (entity.CreateDirectMessageResp, error)
}
