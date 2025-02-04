package entity

import "codebase-app/pkg/types"

type DirectMessagesReq struct {
	UserId string `json:"user_id" validate:"required,ulid"`

	types.MetaQuery
}

type DirectMessage struct {
	Id         string `json:"id" db:"id"`
	BusinessId string `json:"business_id" db:"business_id"`
	Name       string `json:"name" db:"name"`
}

type DirectMessagesResp struct {
	Data []*DirectMessage `json:"items"`
	Meta types.Meta       `json:"meta"`
}
