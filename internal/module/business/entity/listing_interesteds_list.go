package entity

import (
	"codebase-app/pkg/types"

	"github.com/lib/pq"
)

type GetInterestedListingsReq struct {
	UserId   string `validate:"ulid"`
	Page     int    `validate:"required"`
	Paginate int    `validate:"required"`
}

func (r *GetInterestedListingsReq) SetDefault() {
	if r.Paginate < 1 {
		r.Paginate = 10
	}

	if r.Page < 1 {
		r.Page = 1
	}
}

type GetInterestedListingsResp struct {
	Items []InterestedListingItem `json:"items"`
	Meta  types.Meta              `json:"meta"`
}

type InterestedListingItem struct {
	Id       string         `json:"id" db:"id"`
	City     string         `json:"city" db:"city"`
	Province string         `json:"province" db:"province"`
	Title    string         `json:"title" db:"title"`
	Slug     string         `json:"slug"`
	ImgURL   *string        `json:"image_url" db:"image_url"`
	Hashtags pq.StringArray `json:"hashtags" db:"hashtags"`
}
