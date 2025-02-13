package entity

type DeleteListingReq struct {
	UserId string

	Id string `json:"id" validate:"required,ulid"`
}

type AdminDeleteListingReq struct {
	Id string `json:"id" validate:"required,ulid"`
}
