package entity

type ClickAnalyticsReq struct {
	UserId     *string `json:"user_id" validate:"omitempty,ulid"`
	TrackingId *string `json:"tracking_id" validate:"omitempty,ulid"`

	ListingId string `json:"listing_id" validate:"required,ulid"`
}
