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

type UpdateAcceptanceStatusRequest struct {
	UserId string
	Role   string

	CrownerId           string `params:"id" validate:"required,ulid,exist=crowners.id"`
	AcceptanceStatus    string `json:"acceptance_status" validate:"required,oneof=accepted rejected idle"`
	AcceptanceStatusInt int64
}

func (r *UpdateAcceptanceStatusRequest) SetDefaults() {
	switch r.AcceptanceStatus {
	case "idle":
		r.AcceptanceStatusInt = 1
	case "accepted":
		r.AcceptanceStatusInt = 2
	case "rejected":
		r.AcceptanceStatusInt = 3
	}
}
