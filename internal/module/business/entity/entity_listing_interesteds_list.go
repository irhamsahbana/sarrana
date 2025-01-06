package entity

import "codebase-app/pkg/types"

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
	Id                   string  `json:"id" db:"id"`
	CityId               string  `json:"city_id" db:"city_id"`
	ProvinceId           string  `json:"province_id" db:"province_id"`
	City                 string  `json:"city" db:"city"`
	Province             string  `json:"province" db:"province"`
	Title                string  `json:"title" db:"title"`
	Slug                 string  `json:"slug"`
	ListingType          string  `json:"listing_type"`
	ListingTypeFormatted string  `json:"listing_type_formatted"`
	ImgURL               *string `json:"image_url" db:"image_url"`
}
