package entity

import (
	"codebase-app/pkg/types"
	"time"
)

type GetListingHistoriesReq struct {
	UserId string
	Role   string

	Id string `params:"id" validate:"ulid"`

	types.MetaQuery
}

func (r *GetListingHistoriesReq) SetDefault() {
	r.MetaQuery.SetDefault()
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
