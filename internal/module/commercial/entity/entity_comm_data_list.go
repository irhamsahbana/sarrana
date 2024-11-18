package entity

import (
	"codebase-app/pkg/types"
	"time"
)

type GetCommercialsReq struct {
	Name      string `query:"name" validate:"omitempty,min=3"`
	ServiceId string `query:"service_id" validate:"omitempty,exist=commercial_services.id"`
	SortBy    string `query:"sort_by" validate:"oneof=name created_at"`
	SortType  string `query:"sort_type" validate:"oneof=asc desc"`
	Page      int    `query:"page" validate:"required"`
	Paginate  int    `query:"paginate" validate:"required"`
}

func (r *GetCommercialsReq) SetDefault() {
	if r.SortBy == "" {
		r.SortBy = "created_at"
	}
	if r.SortType == "" {
		r.SortType = "desc"
	}
	if r.Page < 1 {
		r.Page = 1
	}
	if r.Paginate < 1 {
		r.Paginate = 10
	}
}

type CommercialItem struct {
	Id          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	City        string    `json:"city" db:"city"`
	Province    string    `json:"province" db:"province"`
	ServiceName string    `json:"service_name" db:"service_name"`
	IsAccepted  bool      `json:"is_accepted" db:"is_accepted"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type GetCommercialsRes struct {
	Items []CommercialItem `json:"items"`
	Meta  types.Meta       `json:"meta"`
}
