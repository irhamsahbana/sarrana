package entity

import "codebase-app/pkg/types"

type DirectMessagesReq struct {
	UserId string `json:"user_id" validate:"required,ulid"`

	types.MetaQuery
}

type DirectMessage struct {
	Id          string  `json:"id" db:"id"`
	BusinessId  string  `json:"business_id" db:"business_id"`
	ImageURL    *string `json:"image_url" db:"image_url"`
	Name        string  `json:"name" db:"name"`
	UnreadCount int     `json:"unread_count" db:"unread_count"`
	LastMessage string  `json:"last_message" db:"last_message"`
	LastCreated string  `json:"last_message_created_at" db:"last_message_created_at"`
}

type DirectMessagesResp struct {
	Data []*DirectMessage `json:"items"`
	Meta types.Meta       `json:"meta"`
}
