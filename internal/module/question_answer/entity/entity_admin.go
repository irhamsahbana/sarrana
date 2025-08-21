package entity

import "time"

type GetQuestionsAdminRequest struct {
	Page     int    `query:"page" validate:"required"`
	Paginate int    `query:"paginate" validate:"required"`
	OrderBy  string `query:"order_by" validate:"omitempty,oneof=oldest latest"`
}

func (r *GetQuestionsAdminRequest) SetDefaults() {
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

type GetQuestionsAdminResponse struct {
	Items []GetQuestionsAdminItem `json:"items"`
	Meta  Meta                    `json:"meta"`
}

type GetQuestionsAdminItem struct {
	Id                  string    `json:"id" db:"id"`
	UserId              string    `json:"user_id" db:"user_id"`
	FName               string    `json:"first_name" db:"first_name"`
	LName               string    `json:"last_name" db:"last_name"`
	Email               string    `json:"email" db:"email"`
	AnswerCounter       int       `json:"answer_counter" db:"answer_counter"`
	EntityType          string    `json:"entity_type" db:"entity_type"`
	EntityTypeFormatted string    `json:"entity_type_formatted"`
	Message             string    `json:"message" db:"message"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time `json:"updated_at" db:"updated_at"`
}

type GetQuestionAdminRequest struct {
	QuestionId string `params:"question_id" validate:"required,ulid"`
}

type GetQuestionAdminResponse struct {
	Id                  string    `json:"id" db:"id"`
	EntityId            string    `json:"entity_id" db:"entity_id"`
	EntityType          string    `json:"entity_type" db:"entity_type"`
	EntityTypeFormatted string    `json:"entity_type_formatted"`
	Message             string    `json:"message" db:"message"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`

	UserId     string  `json:"user_id" db:"user_id"`
	FName      string  `json:"first_name" db:"first_name"`
	LName      string  `json:"last_name" db:"last_name"`
	Email      string  `json:"email" db:"email"`
	ProfilePic *string `json:"profile_picture_url" db:"profile_picture_url"`

	ListingType          *string `json:"listing_type" db:"listing_type"`
	ListingTypeFormatted *string `json:"listing_type_formatted" db:"listing_type_formatted"`
	Title                *string `json:"title" db:"title"`
}

type GetQuestionAnswersAdminRequest struct {
	QuestionId string `params:"question_id" validate:"required,ulid"`
	Page       int    `query:"page" validate:"required"`
	Paginate   int    `query:"paginate" validate:"required"`
}

func (r *GetQuestionAnswersAdminRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 100
	}
}

type GetQuestionAnswersAdminResponse struct {
	Items []GetQuestionAnswersAdminItem `json:"items"`
	Meta  Meta                          `json:"meta"`
}

type GetQuestionAnswersAdminItem struct {
	Id                  string `json:"id" db:"id"`
	EntityType          string `json:"entity_type" db:"entity_type"`
	EntityTypeFormatted string `json:"entity_type_formatted"`
	Message             string `json:"message" db:"message"`

	UserId     string  `json:"user_id" db:"user_id"`
	FName      string  `json:"first_name" db:"first_name"`
	LName      string  `json:"last_name" db:"last_name"`
	Email      string  `json:"email" db:"email"`
	ProfilePic *string `json:"profile_picture_url" db:"profile_picture_url"`

	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type DeleteQuestionAnswerRequest struct {
	UserId string `validate:"ulid"`
	Role   string `validate:"required,oneof=superadmin admin client business"`

	Id string `params:"qa_id" validate:"required,ulid"`
}
