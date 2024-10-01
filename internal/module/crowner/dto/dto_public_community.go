package dto

import (
	"encoding/json"
	"strconv"
	"time"
)

type ListPublicCommunityRequest struct {
	CityId     string `query:"city_id" validate:"omitempty,ulid,exist=cities.id"`
	Title      string `query:"title" validate:"omitempty,max=255"`
	SortType   string `query:"sort_type" validate:"required,oneof=asc desc"`
	SortBy     string `query:"sort_by" validate:"required,oneof=oldest latest title"`
	TagIdsJSON string `query:"tag_ids" validate:"omitempty,json"`
	Page       int    `query:"page" validate:"required,min=1"`
	Paginate   int    `query:"paginate" validate:"required,min=1,max=100"`

	LatStr string `query:"lat" validate:"omitempty,latitude"`
	LngStr string `query:"lng" validate:"omitempty,longitude"`
	// Radius in kilometers
	RadStr string `query:"rad" validate:"omitempty,numeric,gt=0"`

	TagIds []string `json:"tag_ids" validate:"omitempty,unique_in_slice,dive,ulid"`
	Rad    int
}

func (r *ListPublicCommunityRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}

	if r.SortType == "" {
		r.SortType = "desc"
	}

	if r.SortBy == "" {
		r.SortBy = "newest"
	}

	if r.TagIdsJSON != "" {
		if err := json.Unmarshal([]byte(r.TagIdsJSON), &r.TagIds); err != nil {
			r.TagIds = make([]string, 0)
		}
	} else {
		r.TagIds = make([]string, 0)
	}
}

func (r *ListPublicCommunityRequest) CustomValidation() (int, map[string][]string) {
	var errors = make(map[string][]string)

	if r.RadStr != "" {
		rad, err := strconv.Atoi(r.RadStr)
		if err != nil {
			errors["rad"] = append(errors["rad"], "rad must be a number.")
		}
		r.Rad = rad
	}

	if r.LatStr != "" || r.LngStr != "" || r.RadStr != "" {
		if r.LatStr == "" {
			errors["lat"] = append(errors["lat"], "lat is required when lng or rad is provided.")
		}

		if r.LngStr == "" {
			errors["lng"] = append(errors["lng"], "lng is required when lat or rad is provided.")
		}

		if r.RadStr == "" {
			errors["rad"] = append(errors["rad"], "rad is required when lat or lng is provided.")
		}
	}

	if len(errors) > 0 {
		return 400, errors
	}

	errors = nil
	return 0, errors
}

type ListPublicCommunityResponse struct {
	Items []ListCommunityPublic `json:"items"`
	Meta  Meta                  `json:"meta"`
}

type ListCommunityPublic struct {
	Id         string      `json:"id" db:"id"`
	CityId     string      `json:"city_id" db:"city_id"`
	ProvinceId string      `json:"province_id" db:"province_id"`
	Slug       string      `json:"slug" db:"slug"`
	Title      string      `json:"title" db:"title"`
	City       string      `json:"city" db:"city"`
	Province   string      `json:"province" db:"province"`
	ImgUrl     *string     `json:"image_url" db:"image_url"`
	Tags       []PublicTag `json:"tags"`
	CreatedAt  time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at" db:"updated_at"`
}

type DetailPublicCommunityRequest struct {
	Id string `params:"id" validate:"required,ulid"`
}

type DetailPublicCommunityResponse struct {
	Id         string      `json:"id" db:"id"`
	UserId     string      `json:"user_id" db:"user_id"`
	CityId     string      `json:"city_id" db:"city_id"`
	ProvinceId string      `json:"province_id" db:"province_id"`
	HostId     string      `json:"host_id" db:"host_id"`
	HostName   string      `json:"host_name" db:"host_name"`
	HostPicUrl *string     `json:"host_picture_url" db:"host_picture_url"`
	Slug       string      `json:"slug" db:"slug"`
	Title      string      `json:"title" db:"title"`
	City       string      `json:"city" db:"city"`
	Province   string      `json:"province" db:"province"`
	Address    string      `json:"address" db:"address"`
	Lat        float64     `json:"latitude" db:"latitude"`
	Lng        float64     `json:"longitude" db:"longitude"`
	About      string      `json:"about" db:"about"`
	ImgUrl     *string     `json:"image_url" db:"image_url"`
	Tags       []PublicTag `json:"tags"`
	CreatedAt  string      `json:"created_at" db:"created_at"`
	UpdatedAt  string      `json:"updated_at" db:"updated_at"`
}
