package entity

type AddFCMTokenRequest struct {
	UserId string `validate:"required,ulid"`

	Token string `json:"token" validate:"required"`
}
