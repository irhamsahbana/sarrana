package entity

type PublishCommListingReq struct {
	UserId string

	ListingId string `params:"id" validate:"required,ulid"`
	Durattin  int64  `json:"duration" validate:"oneof=1 3 6"`
}
