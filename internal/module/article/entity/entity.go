package entity

import (
	"codebase-app/pkg/types"
	"time"
)

type GetArticlesRequest struct {
	Page     int `query:"page" validate:"required"`
	Paginate int `query:"paginate" validate:"required,max=50"`
}

func (r *GetArticlesRequest) SetDefault() {
	if r.Page < 1 {
		r.Page = 1
	}
	if r.Paginate < 1 {
		r.Paginate = 10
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

	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type ArticleByIdRequest struct { // get article by id and delete article by id
	Id string `params:"id" validate:"ulid"`
}

type GetArticleResponse struct {
	Creator string `json:"creator" db:"creator"`
	Article
}
