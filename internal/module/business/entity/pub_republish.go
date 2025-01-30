package entity

type RepublishListingReq struct {
	UserId string `validate:"ulid"`

	Id       string   `json:"id" validate:"ulid"`
	IsDirect bool     `json:"is_direct"`
	Duration int64    `json:"duration" validate:"required"`
	Boosters []string `json:"boosters" validate:"omitempty,unique_in_slice,dive,oneof=color uplifter premium"`
}
