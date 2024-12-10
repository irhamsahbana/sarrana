package entity

type ToggleListingInterestReq struct {
	UserId string `validate:"ulid"`

	ListingId string `validate:"ulid"`
}
