package entity

type DeleteListingReq struct {
	UserId string

	Id string `json:"id" validate:"required,ulid"`
}
