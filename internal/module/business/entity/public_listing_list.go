package entity

import (
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/types"
	"strconv"
)

type GetPublicRelatedListingsReq struct {
	ListingId  string `query:"listing_id" validate:"omitempty,ulid"`
	BusinessId string `query:"business_id" validate:"omitempty,ulid"`

	GetPublicListingsReq
}

type GetPublicListingsReq struct {
	types.MetaQuery

	ServiceId string `query:"service_id" validate:"omitempty,ulid"`
	SortType  string `query:"sort_type" validate:"oneof=asc desc"`
	SortBy    string `query:"sort_by" validate:"oneof=title oldest latest"`
	Keyword   string `query:"keyword" validate:"omitempty,min=3"`
	Title     string `query:"title"`
	Provider  string `query:"provider" validate:"omitempty,oneof=company personal"`
	CityId    string `query:"city_id" validate:"omitempty,ulid"`
	LatStr    string `query:"lat" validate:"latitude"`
	LngStr    string `query:"lng" validate:"longitude"`
	RadStr    string `query:"rad" validate:"numeric"`
	Location  string `query:"location" validate:"oneof=all local"`

	Rad float64
}

func (r *GetPublicListingsReq) SetDefault() {
	r.MetaQuery.SetDefault()

	if r.SortType == "" {
		r.SortType = "asc"
	}

	if r.SortBy == "" {
		r.SortBy = "latest"
	}

	if r.Location == "" {
		r.Location = "local"
	}
}

func (r *GetPublicListingsReq) Validate() error {
	err := errmsg.NewHttpErrors(400)

	if r.LatStr != "" || r.LngStr != "" || r.RadStr != "" {
		if r.LatStr == "" {
			err.Add("lat", "lat is required when lng or rad is provided")
		}
		if r.LngStr == "" {
			err.Add("lng", "lng is required when lat or rad is provided")
		}

		if r.RadStr == "" {
			err.Add("rad", "rad is required when lat or lng is provided")
		}
	}

	if r.RadStr != "" {
		var errparse error
		r.Rad, errparse = strconv.ParseFloat(r.RadStr, 64)
		if errparse != nil {
			err.Add("rad", "rad must be a valid number")
		}
	}

	if err.HasErrors() {
		return err
	} else {
		return nil
	}
}

type PublicListingItem struct {
	Id          string  `json:"id" db:"id"`
	BusinessId  string  `json:"business_id" db:"business_id"`
	Title       string  `json:"title" db:"title"`
	Slug        string  `json:"slug"`
	ImageURL    *string `json:"image_url" db:"image_url"`
	City        string  `json:"city" db:"city"`
	Province    string  `json:"province" db:"province"`
	Distance    string  `json:"distance" db:"distance"`
	Description string  `json:"description" db:"description"`
	Price       string  `json:"price" db:"price"`
	PaymentType string  `json:"payment_type" db:"payment_type"`
	ColorHex    *string `json:"color_hexadecimal" db:"color_hexadecimal"`

	CmpName       string   `json:"cmp_name" db:"cmp_name"`
	CmpImageURL   *string  `json:"cmp_image_url" db:"cmp_image_url"`
	Rating        *float64 `json:"rating" db:"rating"`
	TotalReviews  int      `json:"total_reviews" db:"total_reviews"`
	IsCompany     bool     `json:"is_company" db:"is_company"`
	Boosters      []string `json:"boosters"`
	IsBoostColor  bool     `json:"is_boost_color"`
	IsBoostUplift bool     `json:"is_boost_uplift"`
	IsBoostSize   bool     `json:"is_boost_size"`
}

type GetPublicListingsResp struct {
	Items []PublicListingItem `json:"items"`
	Meta  types.Meta          `json:"meta"`
}
