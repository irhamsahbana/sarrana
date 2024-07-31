package entity

type NotifyUserRequest struct {
	UserId  string `json:"user_id" validate:"required,ulid"`
	Title   string `json:"title" validate:"required"`
	Body    string `json:"body" validate:"required"`
	Payload string `json:"payload" validate:"omitempty,json"`
}
