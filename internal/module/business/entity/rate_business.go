package entity

type RateBusinessReq struct {
	UserId string `validate:"ulid"`

	BusinessId string `validate:"ulid"`
	Rate       int    `json:"rate" validate:"required,min=1,max=5"`
}
