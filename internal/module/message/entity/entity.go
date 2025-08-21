package entity

import (
	"codebase-app/pkg/types"
	"time"
)

type MessagesRequest struct {
	UserId    string `validate:"ulid"`
	CrownerId string ` query:"room_id" validate:"ulid"`

	types.MetaQuery
}

func (r *MessagesRequest) SetDefault() {
	r.MetaQuery.SetDefault()
}

type MessagesResponse struct {
	Items []Message  `json:"items"`
	Meta  types.Meta `json:"meta"`
}

type Message struct {
	Fname         string    `json:"first_name" db:"first_name"`
	LName         string    `json:"last_name" db:"last_name"`
	ProfilePicUrl *string   `json:"profile_picture_url" db:"profile_picture_url"`
	Message       string    `json:"message" db:"message"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}
