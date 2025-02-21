package entity

type UpdateProfileReq struct {
	UserId string

	CityId string `json:"city_id" validate:"ulid,exist=cities.id"`

	BusinessNumber *string `json:"business_number" validate:"omitempty,min=3"`
	Name           string  `json:"name" validate:"required,min=3"`
	FName          *string `json:"first_name" validate:"omitempty,min=3"`
	LName          *string `json:"last_name" validate:"omitempty,min=3"`
	Username       *string `json:"username" validate:"omitempty,min=3"`
	Address        *string `json:"address" validate:"omitempty,min=3"`
	Lat            float64 `json:"latitude" validate:"latitude"`
	Lng            float64 `json:"longitude" validate:"longitude"`
	About          string  `json:"about" validate:"required,min=3"`
}
