package entity

import (
	"time"
)

type CreateQuestionRequest struct {
	UserId           string `validate:"required"`
	EntityId         string `json:"entity_id" validate:"required,ulid"`
	Message          string `json:"message" validate:"required"`
	EntityType       string `json:"entity_type" validate:"required,oneof=crowners commercial_listings business_listings"`
	IsSafeGuardError bool
}

type CreateQuestionResponse struct {
	Id         string `json:"id" db:"id"`
	EntityId   string `json:"entity_id" db:"entity_id"`
	UserId     string `json:"user_id" db:"user_id"`
	Message    string `json:"message" db:"message"`
	EntityType string `json:"entity_type" db:"entity_type"`
}

type CreateAnswerRequest struct {
	UserId           string
	QuestionId       string `params:"entity_id" validate:"required,ulid"`
	Message          string `json:"message" validate:"required"`
	IsSafeGuardError bool
}

type CreateAnswerResponse struct {
	Id          string `json:"id" db:"id"`
	QuestionsId string `json:"questions_id" db:"parent_id"`
	UserId      string `json:"user_id" db:"user_id"`
	Message     string `json:"message" db:"message"`
}

type GetQuestionsRequest struct {
	Page       int    `query:"page" validate:"required"`
	Paginate   int    `query:"paginate" validate:"required"`
	OrderBy    string `query:"order_by" validate:"omitempty,oneof=oldest latest"`
	EntityId   string `query:"entity_id" validate:"required,ulid"`
	EntityType string `query:"entity_type" validate:"required,oneof=crowners commercial_listings business_listings"`
}

func (r *GetQuestionsRequest) SetDefaults() {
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

type GetQuestionsResponse struct {
	Items []GetQuestionsItem `json:"items"`
	Meta  Meta               `json:"meta"`
}

type GetQuestionsItem struct {
	Id            string    `json:"id" db:"id"`
	UserId        string    `json:"user_id" db:"user_id"`
	FName         string    `json:"first_name" db:"first_name"`
	LName         string    `json:"last_name" db:"last_name"`
	ProfilePic    *string   `json:"profile_picture_url" db:"profile_picture_url"`
	Message       string    `json:"message" db:"message"`
	AnswerCounter int       `json:"answer_counter" db:"answer_counter"`
	IsAuthor      bool      `json:"is_author"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

type GetQuestionAnswersRequest struct {
	Page     int `json:"page" validate:"required"`
	Paginate int `json:"paginate" validate:"required"`

	QuestionId string `params:"entity_id" validate:"required,ulid"`
}

func (r *GetQuestionAnswersRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 100
	}
}

type GetQuestionAnswersResponse struct {
	Items []GetQuestionAnswersItem `json:"items"`
	Meta  Meta                     `json:"meta"`
}

type GetQuestionAnswersItem struct {
	Id          string    `json:"id" db:"id"`
	UserId      string    `json:"user_id" db:"user_id"`
	FName       string    `json:"first_name" db:"first_name"`
	LName       string    `json:"last_name" db:"last_name"`
	ProfilePice *string   `json:"profile_picture_url" db:"profile_picture_url"`
	Message     string    `json:"message" db:"message"`
	IsAuthor    bool      `json:"is_author"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type Meta struct {
	Page      int `json:"page"`
	Paginate  int `json:"paginate"`
	TotalData int `json:"total_data"`
	TotalPage int `json:"total_page"`
}

func (r *Meta) CountTotalPage(page, paginate, totalData int) {
	r.Page = page
	r.Paginate = paginate

	if totalData == 0 {
		r.TotalPage = 1
		return
	}

	r.TotalData = totalData
	r.TotalPage = totalData / r.Paginate
	if totalData%r.Paginate > 0 {
		r.TotalPage++
	}

	// if totalData == 0, then totalPage should be 1
	if r.TotalPage == 0 {
		r.TotalPage = 1
	}
}

type QnaAnalyticsReq struct {
	UserId    string `json:"user_id" validate:"omitempty,ulid"`
	ListingId string `json:"listing_id" validate:"required,ulid"`
}
