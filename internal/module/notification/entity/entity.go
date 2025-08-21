package entity

type MarkAllAsReadRequest struct {
	UserId string `validate:"required,ulid"`
}
