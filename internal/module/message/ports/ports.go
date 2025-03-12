package ports

import (
	"codebase-app/internal/module/message/entity"
	"context"
)

type MessageRepository interface {
	GetMessages(ctx context.Context, req *entity.MessagesRequest) (entity.MessagesResponse, error)

	GetDirectConversations(ctx context.Context, req *entity.DirectConversationsReq) (entity.DirectConversationsResp, error)
	CreateDirectMessage(ctx context.Context, req *entity.CreateDirectMessageReq) (entity.CreateDirectMessageResp, error)
	GetDirectMessages(ctx context.Context, req *entity.DirectMessagesReq) (entity.DirectMessagesResp, error)
	GetDirectMessage(ctx context.Context, req *entity.DirectMessageDetailReq) (entity.DirectMessageDetailResp, error)
	UnreadDirectMessageCounters(ctx context.Context, req *entity.UnreadDirectMessageCountersReq) (entity.UnreadDirectMessageCountersResp, error)

	MessageAnalytics(ctx context.Context, req *entity.MessageAnalyticsReq) error
}

type MessageService interface {
	GetMessages(ctx context.Context, req *entity.MessagesRequest) (entity.MessagesResponse, error)

	GetDirectConversations(ctx context.Context, req *entity.DirectConversationsReq) (entity.DirectConversationsResp, error)
	CreateDirectMessage(ctx context.Context, req *entity.CreateDirectMessageReq) (entity.CreateDirectMessageResp, error)
	GetDirectMessages(ctx context.Context, req *entity.DirectMessagesReq) (entity.DirectMessagesResp, error)
	GetDirectMessage(ctx context.Context, req *entity.DirectMessageDetailReq) (entity.DirectMessageDetailResp, error)
	UnreadDirectMessageCounters(ctx context.Context, req *entity.UnreadDirectMessageCountersReq) (entity.UnreadDirectMessageCountersResp, error)

	MessageAnalytics(ctx context.Context, req *entity.MessageAnalyticsReq) error
}
