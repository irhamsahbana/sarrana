package entity

import "time"

type TakeActionReportRequest struct {
	Id string `params:"report_id" validate:"required,ulid"`
}

type GetReportsRequest struct {
	Page          int    `query:"page" validate:"required"`
	Paginate      int    `query:"paginate" validate:"required"`
	EntityType    string `query:"entity_type" validate:"omitempty,oneof=crowners question_answers owners commercials"`
	IsActionTaken string `query:"is_action_taken" validate:"omitempty,oneof=true false"`
	OrderBy       string `query:"order_by" validate:"oneof=oldest latest"`
}

func (r *GetReportsRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}

	if r.OrderBy == "" {
		r.OrderBy = "oldest"
	}
}

type GetReportsResponse struct {
	Items []GetReportsResponseItem `json:"items"`
	Meta  Meta                     `json:"meta"`
}

type GetReportsResponseItem struct {
	Id                  string    `json:"id" db:"id"`
	UserId              string    `json:"user_id" db:"user_id"`
	Fname               string    `json:"first_name" db:"first_name"`
	Lname               string    `json:"last_name" db:"last_name"`
	Email               string    `json:"email" db:"email"`
	EntityType          string    `json:"entity_type" db:"entity_type"`
	EntityTypeFormatted string    `json:"entity_type_formatted"`
	IsActionTaken       bool      `json:"is_action_taken" db:"is_action_taken"`
	Message             string    `json:"message" db:"message"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time `json:"updated_at" db:"updated_at"`
}

type GetReportRequest struct {
	Id string `params:"report_id" validate:"required,ulid"`
}

type GetReportResponse struct {
	Id                  string    `json:"id" db:"id"`
	UserId              string    `json:"user_id" db:"user_id"`
	EntityId            string    `json:"entity_id" db:"entity_id"`
	EntityTitle         string    `json:"entity_title" db:"entity_title"`
	EntityType          string    `json:"entity_type" db:"entity_type"`
	EntitySubType       *string   `json:"entity_sub_type" db:"entity_sub_type"`
	EntityTypeFormatted string    `json:"entity_type_formatted"`
	FName               string    `json:"first_name" db:"first_name"`
	LName               string    `json:"last_name" db:"last_name"`
	Email               string    `json:"email" db:"email"`
	ProfilePic          *string   `json:"profile_picture_url" db:"profile_picture_url"`
	Message             string    `json:"message" db:"message"`
	IsActionTaken       bool      `json:"is_action_taken" db:"is_action_taken"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time `json:"updated_at" db:"updated_at"`
}
