package entity

type ClickAnalyticsReq struct {
	UserId *string `json:"user_id" validate:"omitempty,ulid"`

	ListingId string `json:"listing_id" validate:"required,ulid"`
	IP        string `json:"ip" validate:"ipv4"`
}
