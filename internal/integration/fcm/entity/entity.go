package entity

type NotifyUserRequest struct {
	UserId  string `json:"user_id" validate:"required,ulid"`
	Title   string `json:"title" validate:"required"`
	Body    string `json:"body" validate:"required"`
	Link    string `json:"link" validate:"omitempty,url"`
	Payload string `json:"payload" validate:"omitempty,json"`
}
