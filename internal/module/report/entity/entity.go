package entity

type ReportReason struct {
	Id    string `json:"id" db:"id"`
	Label string `json:"label" db:"label"`
}

type CreateReportRequest struct {
	UserId string `prop:"user_id" validate:"required"`

	EntityId   string `json:"entity_id" validate:"required,ulid"`
	EntityType string `json:"entity_type" validate:"oneof=crowners question_answers"`
	Message    string `json:"message" validate:"required"`
}

type NotifySuperadminRequest struct {
	UserId string `validate:"ulid"`

	Id    string `json:"id" validate:"ulid" `
	Types string `json:"type" validate:"oneof=events communities community-tutors qna"`
}

type NotifySuperadminResult struct {
	Title string
	Body  string
	Link  string
}
