package dto

import (
	"encoding/json"
	"strconv"
	"time"
)

type ListPublicCommunityTutorRequest struct {
	CityId        string `query:"city_id" validate:"omitempty,ulid,exist=cities.id"`
	Title         string `query:"title" validate:"omitempty,max=255"`
	HourlyRateMin string `query:"hourly_rate_min" validate:"omitempty,numeric"`
	HourlyRateMax string `query:"hourly_rate_max" validate:"omitempty,numeric"`
	TagIdsJSON    string `query:"tag_ids" validate:"omitempty,json"`

	Page     int    `query:"page" validate:"required,min=1"`
	Paginate int    `query:"paginate" validate:"required,min=1,max=100"`
	SortBy   string `query:"sort_by" validate:"required,oneof=oldest latest title hourly_rate"`
	SortType string `query:"sort_type" validate:"required,oneof=asc desc"`

	LatStr string `query:"lat" validate:"omitempty,latitude"`
	LngStr string `query:"lng" validate:"omitempty,longitude"`
	RadStr string `query:"rad" validate:"omitempty,numeric,gt=0"` // Radius in kilometers

	TagIds           []string `json:"tag_ids" validate:"omitempty,unique_in_slice,dive,ulid"`
	HourlyRateMinNum float64
	HourlyRateMaxNum float64
	Rad              int
}

func (r *ListPublicCommunityTutorRequest) SetDefaults() {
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
		r.SortBy = "latest"
	}

	if r.TagIdsJSON != "" {
		if err := json.Unmarshal([]byte(r.TagIdsJSON), &r.TagIds); err != nil {
			r.TagIds = make([]string, 0)
		}
	} else {
		r.TagIds = make([]string, 0)
	}
}

func (r *ListPublicCommunityTutorRequest) CustomValidation() (int, map[string][]string) {
	errors := make(map[string][]string)

	if r.HourlyRateMin != "" {
		hourlyRateMin, err := strconv.ParseFloat(r.HourlyRateMin, 64)
		if err != nil {
			errors["hourly_rate_min"] = append(errors["hourly_rate_min"], "hourly_rate_min must be a number")
		}
		r.HourlyRateMinNum = hourlyRateMin
	}

	if r.HourlyRateMax != "" {
		hourlyRateMax, err := strconv.ParseFloat(r.HourlyRateMax, 64)
		if err != nil {
			errors["hourly_rate_max"] = append(errors["hourly_rate_max"], "hourly_rate_max must be a number")
		}
		r.HourlyRateMaxNum = hourlyRateMax
	}

	if r.RadStr != "" {
		rad, err := strconv.Atoi(r.RadStr)
		if err != nil {
			errors["rad"] = append(errors["rad"], "rad must be a number")
		}
		r.Rad = rad

		if r.Rad <= 0 {
			errors["rad"] = append(errors["rad"], "rad must be greater than or equal to 0")
		}
	}

	if r.LatStr != "" || r.LngStr == "" || r.RadStr == "" {
		if r.LatStr == "" {
			errors["lat"] = append(errors["lat"], "lat is required when lng or rad is provided")
		}

		if r.LngStr == "" {
			errors["lng"] = append(errors["lng"], "lng is required when lat or rad is provided")
		}

		if r.RadStr == "" {
			errors["rad"] = append(errors["rad"], "rad is required when lat or lng is provided")
		}
	}

	errors = nil
	return 0, errors
}

type ListPublicCommunityTutorResponse struct {
	Items []ListCommunityTutorPublic `json:"items"`
	Meta  Meta                       `json:"meta"`
}

type ListCommunityTutorPublic struct {
	Id                  string      `json:"id" db:"id"`
	CityId              string      `json:"city_id" db:"city_id"`
	ProvinceId          string      `json:"province_id" db:"province_id"`
	Slug                string      `json:"slug" db:"slug"`
	Title               string      `json:"title" db:"title"`
	City                string      `json:"city" db:"city"`
	Province            string      `json:"province" db:"province"`
	HourlyRate          float64     `json:"hourly_rate" db:"hourly_rate"`
	HourlyRateFormatted string      `json:"hourly_rate_formatted"`
	ImgUrl              *string     `json:"image_url" db:"image_url"`
	Tags                []PublicTag `json:"tags"`
	CreatedAt           time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time   `json:"updated_at" db:"updated_at"`
}

type DetailPublicCommunityTutorRequest struct {
	Id string `params:"id" validate:"required,ulid"`
}

type DetailPublicCommunityTutorResponse struct {
	Id                  string      `json:"id" db:"id"`
	UserId              string      `json:"user_id" db:"user_id"`
	CityId              string      `json:"city_id" db:"city_id"`
	ProvinceId          string      `json:"province_id" db:"province_id"`
	Slug                string      `json:"slug" db:"slug"`
	Title               string      `json:"title" db:"title"`
	HostId              string      `json:"host_id" db:"host_id"`
	HostName            string      `json:"host_name" db:"host_name"`
	HostPictureUrl      *string     `json:"host_picture_url" db:"host_picture_url"`
	City                string      `json:"city" db:"city"`
	Province            string      `json:"province" db:"province"`
	About               string      `json:"about" db:"about"`
	HourlyRate          float64     `json:"hourly_rate" db:"hourly_rate"`
	HourlyRateFormatted string      `json:"hourly_rate_formatted"`
	ImgUrl              *string     `json:"image_url" db:"image_url"`
	Tags                []PublicTag `json:"tags"`
	CreatedAt           time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time   `json:"updated_at" db:"updated_at"`
}
