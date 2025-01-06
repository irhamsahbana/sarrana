package entity

import (
	"codebase-app/pkg/types"
	"time"
)

type GetListingHistoriesReq struct {
	UserId string
	Role   string

	Id       string `params:"id" validate:"ulid"`
	Page     int    `query:"page" validate:"required"`
	Paginate int    `query:"paginate" validate:"required"`
}

func (r *GetListingHistoriesReq) SetDefault() {
	if r.Paginate < 1 {
		r.Paginate = 10
	}

	if r.Page < 1 {
		r.Page = 1
	}
}

type GetListingHistoriesResp struct {
	Items []ListingHistoryItem `json:"items"`
	Meta  types.Meta           `json:"meta"`
}

type ListingHistoryItem struct {
	Status    string    `json:"status" db:"status"`
	Desc      *string   `json:"description" db:"description"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
