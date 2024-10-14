package entity

import (
	"codebase-app/pkg/types"
	"time"
)

/* common */
type Tag struct {
	Id    string `json:"id" db:"id"`
	Title string `json:"title" db:"title"`
}

type TagResult struct {
	CrownerId string `db:"crowner_id"`
	Tag
}

/* profile - interests */
type GetProfileInterestsRequest struct {
	UserId   string
	Page     int `query:"page" validate:"required"`
	Paginate int `query:"paginate" validate:"required"`
}

func (r *GetProfileInterestsRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}
}

type GetProfileInterestsResponse struct {
	Items []InterestItem `json:"items"`
	Meta  types.Meta     `json:"meta"`
}

type InterestItem struct {
	Id                   string  `json:"id" db:"id"`
	ProvinceId           string  `json:"province_id" db:"province_id"`
	CityId               string  `json:"city_id" db:"city_id"`
	ListingType          string  `json:"listing_type" db:"listing_type"`
	ListingTypeFormatted string  `json:"listing_type_formatted" db:"listing_type_formatted"`
	City                 string  `json:"city" db:"city"`
	Province             string  `json:"province" db:"province"`
	Title                string  `json:"title" db:"title"`
	Slug                 string  `json:"slug" db:"slug"`
	ImgUrl               *string `json:"image_url" db:"image_url"`
}

/* profile - communities */
type GetProfileCommunitiesRequest struct {
	UserId   string
	Page     int `query:"page" validate:"required"`
	Paginate int `query:"paginate" validate:"required"`
}

func (r *GetProfileCommunitiesRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}
}

type GetProfileCommunitiesResponse struct {
	Items []CommunityItem `json:"items"`
	Meta  types.Meta      `json:"meta"`
}

type CommunityItem struct {
	Id         string    `json:"id" db:"id"`
	CityId     string    `json:"city_id" db:"city_id"`
	ProvinceId string    `json:"province_id" db:"province_id"`
	Slug       string    `json:"slug" db:"slug"`
	Title      string    `json:"title" db:"title"`
	City       string    `json:"city" db:"city"`
	Province   string    `json:"province" db:"province"`
	ImgUrl     *string   `json:"image_url" db:"image_url"`
	Tags       []Tag     `json:"tags"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

/* profile - events */
type GetProfileEventsRequest struct {
	UserId   string
	Page     int `query:"page" validate:"required"`
	Paginate int `query:"paginate" validate:"required"`
}

func (r *GetProfileEventsRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}
}

type GetProfileEventsResponse struct {
	Items []EventItem `json:"items"`
	Meta  types.Meta  `json:"meta"`
}

type EventItem struct {
	Id             string    `json:"id" db:"id"`
	CityId         string    `json:"city_id" db:"city_id"`
	ProvinceId     string    `json:"province_id" db:"province_id"`
	TimezoneId     string    `json:"timezone_id" db:"timezone_id"`
	CommunityId    *string   `json:"community_id" db:"community_id"`
	City           string    `json:"city" db:"city"`
	Province       string    `json:"province" db:"province"`
	TzId           string    `json:"timezone_identifier" db:"timezone_identifier"`
	GmtOffset      string    `json:"gmt_offset" db:"gmt_offset"`
	Latitude       float64   `json:"latitude" db:"latitude"`
	Longitude      float64   `json:"longitude" db:"longitude"`
	CommunityName  *string   `json:"community_name" db:"community_name"`
	Title          string    `json:"title" db:"title"`
	Datetime       string    `json:"date_time" db:"date_time"`
	Price          float64   `json:"price" db:"price"`
	PriceFormatted string    `json:"price_formatted" db:"price_formatted"`
	Slug           string    `json:"slug" db:"slug"`
	ImgUrl         *string   `json:"image_url" db:"image_url"`
	Tags           []Tag     `json:"tags"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

/* profile - community tutors */
type GetProfileCommunityTutorsRequest struct {
	UserId   string
	Page     int `query:"page" validate:"required"`
	Paginate int `query:"paginate" validate:"required"`
}

func (r *GetProfileCommunityTutorsRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}
}

type GetProfileCommunityTutorsResponse struct {
	Items []CommunityTutorItem `json:"items"`
	Meta  types.Meta           `json:"meta"`
}

type CommunityTutorItem struct {
	Id                  string    `json:"id" db:"id"`
	CityId              string    `json:"city_id" db:"city_id"`
	ProvinceId          string    `json:"province_id" db:"province_id"`
	Slug                string    `json:"slug" db:"slug"`
	Title               string    `json:"title" db:"title"`
	City                string    `json:"city" db:"city"`
	Province            string    `json:"province" db:"province"`
	HourlyRate          float64   `json:"hourly_rate" db:"hourly_rate"`
	HourlyRateFormatted string    `json:"hourly_rate_formatted" db:"hourly_rate_formatted"`
	ImgUrl              *string   `json:"image_url" db:"image_url"`
	Tags                []Tag     `json:"tags"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time `json:"updated_at" db:"updated_at"`
}
