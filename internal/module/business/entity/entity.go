package entity

import (
	"codebase-app/pkg/types"
)

type GetListingsReq struct {
	UserId string
	Role   string

	Page             int    `query:"page" validate:"required"`
	Paginate         int    `query:"paginate" validate:"required"`
	SortBy           string `query:"sort_by" validate:"oneof=created_at title"`
	SortType         string `query:"sort_type" validate:"oneof=asc desc"`
	AcceptanceStatus string `query:"acceptance_status" validate:"omitempty,oneof=created awaiting_approval published rejected expired"`
	IsPublished      string `query:"is_published" validate:"omitempty,oneof=true false"`
	Title            string `query:"title" validate:"omitempty,min=3"`
	CommercialName   string `query:"commercial_name" validate:"omitempty,min=3"`
	IsNeedAction     string `query:"is_need_action" validate:"omitempty,oneof=true false"`
}

func (r *GetListingsReq) SetDefault() {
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
}

type GetListingsResp struct {
	Items []ListingItem `json:"items"`
	Meta  types.Meta    `json:"meta"`
}

type ListingItem struct {
	Id                       string  `json:"id" db:"id"`
	BusinessName             *string `json:"business_name,omitempty" db:"business_name"`
	Title                    string  `json:"title" db:"title"`
	Price                    float64 `json:"price" db:"price"`
	PaymentType              string  `json:"payment_type" db:"payment_type"`
	City                     string  `json:"city" db:"city"`
	Province                 string  `json:"province" db:"province"`
	AcceptanceStatus         string  `json:"acceptance_status" db:"acceptance_status"`
	AcceptanceStatusFormated string  `json:"acceptance_status_formatted" db:"acceptance_status_formatted"`
	ImageURL                 string  `json:"image_url" db:"image_url"`
	CreatedAt                string  `json:"created_at" db:"created_at"`
	EndDate                  *string `json:"end_date" db:"end_date"`
}

type ToggleCommListingPublishmentReq struct {
	UserId string

	Id string `json:"id" validate:"required,ulid"`
}

type ToggleCommListingPublishmentRes struct {
	Message string
}
