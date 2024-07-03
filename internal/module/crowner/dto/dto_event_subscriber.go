package dto

type ToggleInterestRequest struct {
	UserId string
	Id     string `param:"id" validate:"required,ulid,exist=crowners.id"`
}

type ToggleEventRsvpRequest struct {
	UserId string
	Id     string `param:"id" validate:"required,ulid,exist=crowners.id"`
}
