package entity

import "codebase-app/pkg/types"

type DirectConversationsReq struct {
	UserId string `json:"user_id" validate:"required,ulid"`

	ConversationId string `json:"conversation_id" validate:"required,ulid"`
	types.MetaQuery
}

type Conversation struct {
	Id                string  `json:"id" db:"id"`
	UserId            string  `json:"user_id" db:"user_id"`
	Name              string  `json:"name" db:"name"`
	ProfilePictureUrl *string `json:"profile_picture_url" db:"image_url"`
	Message           string  `json:"message" db:"message"`
	CreatedAt         string  `json:"created_at" db:"created_at"`
}

type DirectConversationsResp struct {
	Data []*Conversation `json:"items"`
	Meta types.Meta      `json:"meta"`
}
