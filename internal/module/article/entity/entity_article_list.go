package entity

import (
	"codebase-app/pkg/types"
	"encoding/json"
)

type GetArticlesRequest struct {
	Page       int      `query:"page" validate:"required"`
	Paginate   int      `query:"paginate" validate:"required,max=50"`
	CategoryId string   `query:"category_id" validate:"omitempty,ulid"`
	Title      string   `query:"title" validate:"omitempty,min=3,max=100"`
	SortBy     string   `query:"sort_by" validate:"omitempty,oneof=title created_at"`
	SortType   string   `query:"sort_type" validate:"omitempty,oneof=asc desc"`
	TagsString string   `query:"tags" validate:"omitempty,json"`
	Tags       []string `json:"tags"`
}

func (r *GetArticlesRequest) SetDefault() {
	if r.Page < 1 {
		r.Page = 1
	}
	if r.Paginate < 1 {
		r.Paginate = 10
	}

	if r.SortBy == "" {
		r.SortBy = "created_at"
	}

	if r.SortType == "" {
		r.SortType = "desc"
	}

	if r.TagsString != "" {
		_ = json.Unmarshal([]byte(r.TagsString), &r.Tags)
	}

}

type GetArticlesResponse struct {
	Items []Article  `json:"items"`
	Meta  types.Meta `json:"meta"`
}

type Article struct {
	Id         string `json:"id" db:"id"`
	CategoryId string `json:"category_id" db:"category_id"`
	Category   string `json:"category" db:"category"`
	Title      string `json:"title" db:"title"`
	Creator    string `json:"creator" db:"creator"`
	ImageUrl   string `json:"image_url" db:"image_url"`

	CreatedAt string `json:"created_at" db:"created_at"`
	UpdatedAt string `json:"updated_at" db:"updated_at"`
}
