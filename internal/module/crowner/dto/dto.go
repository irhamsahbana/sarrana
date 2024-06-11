package dto

type DeletePubEventRequest struct {
	UserId string
	Role   string

	EventId string `params:"id" validate:"required,ulid,exist=crowners.id"`
}

type UpdatePubEventVisibilityRequest struct {
	UserId string
	Role   string

	EventId    string `params:"id" validate:"required,ulid,exist=crowners.id"`
	Visibility bool   `json:"visibility"`
}

type DeleteEventRequest struct {
	UserId  string
	EventId string `params:"id" validate:"required,ulid"`
}
