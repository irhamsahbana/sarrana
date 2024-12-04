package entity

import (
	"codebase-app/pkg/types"
	"strconv"
)

type GetPublicListingsReq struct {
	Page      int    `query:"page" validate:"required"`
	Paginate  int    `query:"paginate" validate:"required"`
	SortType  string `query:"sort_type" validate:"oneof=asc desc"`
	SortBy    string `query:"sort_by" validate:"oneof=title created_at updated_at"`
	Title     string `query:"title"`
	CityId    string `query:"city_id" validate:"omitempty,ulid"`
	LatStr    string `query:"lat" validate:"omitempty,latitude"`
	LngStr    string `query:"lng" validate:"omitempty,longitude"`
	RadStr    string `query:"rad" validate:"omitempty,numeric"`
	ServiceId string `query:"service_id" validate:"omitempty,ulid"`

	Rad float64
}

func (r *GetPublicListingsReq) SetDefault() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}

	if r.SortType == "" {
		r.SortType = "asc"
	}

	if r.SortBy == "" {
		r.SortBy = "created_at"
	}
}

func (r *GetPublicListingsReq) CustomValidation() (int, map[string][]string) {
	var errs = make(map[string][]string)

	if r.LatStr != "" || r.LngStr != "" || r.RadStr != "" {
		if r.LatStr == "" {
			errs["lat"] = append(errs["lat"], "lat is required when lng or rad is provided")
		}

		if r.LngStr == "" {
			errs["lng"] = append(errs["lng"], "lng is required when lat or rad is provided")
		}

		if r.RadStr == "" {
			errs["rad"] = append(errs["rad"], "rad is required when lat or lng is provided")
		}
	}

	if r.RadStr != "" {
		var err error
		r.Rad, err = strconv.ParseFloat(r.RadStr, 64)
		if err != nil {
			errs["rad"] = append(errs["rad"], "rad must be a valid number")
		}
	}

	if len(errs) > 0 {
		return 400, errs
	}

	return 0, nil
}

type PublicListingItem struct {
	Id          string  `json:"id" db:"id"`
	Title       string  `json:"title" db:"title"`
	Slug        string  `json:"slug"`
	ServiceName string  `json:"service_name" db:"service_name"`
	ImageURL    *string `json:"image_url" db:"image_url"`
	City        string  `json:"city" db:"city"`
	Province    string  `json:"province" db:"province"`
}

type GetPublicListingsRes struct {
	Items []PublicListingItem `json:"items"`
	Meta  types.Meta          `json:"meta"`
}
