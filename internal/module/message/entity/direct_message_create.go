package entity

type CreateDirectMessageReq struct {
	UserId string `json:"user_id" validate:"required,ulid"`

	RecipientId string `json:"recipient_id" validate:"required,ulid"`
	ListingId   string `json:"listing_id" validate:"required,ulid"`
}

type CreateDirectMessageResp struct {
	Id string `json:"id"`
}

type DirectMessageDetailReq struct {
	UserId string `json:"user_id" validate:"required,ulid"`

	ConversationId string `json:"conversation_id" validate:"required,ulid"`
}

type DirectMessageDetailResp struct {
	Id string `json:"id" db:"id"`

	LoggedInBusinessId    string `json:"logged_in_business_id" db:"logged_in_business_id"`
	ChatPartnerBusinessId string `json:"chat_partner_business_id" db:"chat_partner_business_id"`

	ChatPartnerBusinessName string  `json:"chat_partner_business_name" db:"chat_partner_business_name"`
	ChatPartnerBusinessImg  *string `json:"chat_partner_business_image_url" db:"chat_partner_business_image_url"`
}

type MessageAnalyticsReq struct {
	UserId    string `json:"user_id" validate:"omitempty,ulid"`
	ListingId string `json:"listing_id" validate:"required,ulid"`
}
