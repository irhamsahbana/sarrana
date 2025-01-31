package entity

type CreateDirectMessageReq struct {
	UserId string `json:"user_id" validate:"required,ulid"`

	RecipientId string `json:"recipient_id" validate:"required,ulid"`
}

type CreateDirectMessageResp struct {
	Id string `json:"id"`
}
