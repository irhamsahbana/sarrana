package entity

type PublishCommListingReq struct {
	UserId string `validate:"ulid"`

	ListingId string `params:"id" validate:"required,ulid"`
	Duration  int64  `json:"duration" validate:"required"`
	IsDirect  bool
}
