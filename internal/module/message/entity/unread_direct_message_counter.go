package entity

type UnreadDirectMessageCountersReq struct {
	UserId string `json:"user_id" validate:"required,ulid"`
}

type UnreadDirectMessageCountersResp struct {
	UnreadCount int `json:"unread_count"`
}
