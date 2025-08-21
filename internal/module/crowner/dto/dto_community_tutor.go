package dto

import (
	"encoding/json"
	"mime/multipart"
	"time"

	"github.com/rs/zerolog/log"
)

type CreateCommunityTutorRequest struct {
	UserId string

	CityId  string                `form:"city_id" validate:"required,ulid,exist=cities.id"`
	Title   string                `form:"title" validate:"required,max=255"`
	Address string                `form:"address" validate:"required,max=255"`
	Lat     float64               `form:"latitude" validate:"required,latitude"`
	Long    float64               `form:"longitude" validate:"required,longitude"`
	About   string                `form:"about" validate:"required"`
	Image   *multipart.FileHeader `form:"image"`

	HourlyRate float64 `form:"hourly_rate"`
	TagsJSON   string  `form:"tags" validate:"json"`

	Tags []string `json:"tags" validate:"min=3,unique_in_slice,dive,ulid,exist=tags.id"`

	ImgUrl      *string
	ImgFilename *string
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *CreateCommunityTutorRequest) SetDefaults() {
	if r.TagsJSON != "" {
		if err := json.Unmarshal([]byte(r.TagsJSON), &r.Tags); err != nil {
			log.Error().Err(err).Any("json", r.TagsJSON).Msg("failed to unmarshal tags jsonpayload")
			r.Tags = make([]string, 0)
		}
	} else {
		r.Tags = make([]string, 0)
	}
}

type UpdateCommunityTutorRequest struct {
	UserId string
	Role   string

	Id      string                `params:"id" validate:"required,ulid,exist=crowners.id"` // crowners.id
	CityId  string                `form:"city_id" validate:"required,ulid,exist=cities.id"`
	Title   string                `form:"title" validate:"required,max=255"`
	Address string                `form:"address" validate:"required,max=255"`
	Lat     float64               `form:"latitude" validate:"required,latitude"`
	Long    float64               `form:"longitude" validate:"required,longitude"`
	About   string                `form:"about" validate:"required"`
	Image   *multipart.FileHeader `form:"image"`

	HourlyRate float64 `form:"hourly_rate"`
	TagsJSON   string  `form:"tags" validate:"json"`

	Tags []string `json:"tags" validate:"min=3,unique_in_slice,dive,ulid,exist=tags.id"`

	ImgUrl      *string
	ImgFilename *string
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *UpdateCommunityTutorRequest) SetDefaults() {
	if r.TagsJSON != "" {
		if err := json.Unmarshal([]byte(r.TagsJSON), &r.Tags); err != nil {
			log.Error().Err(err).Any("json", r.TagsJSON).Msg("failed to unmarshal tags jsonpayload")
			r.Tags = make([]string, 0)
		}
	} else {
		r.Tags = make([]string, 0)
	}
}

type ListCommunityTutorRequest struct {
	UserId string
	Role   string

	Title          string `query:"title" validate:"omitempty,max=255"`
	AcceptanceStat string `query:"acceptance_status" validate:"omitempty,oneof=idle accepted rejected"`
	IsVisible      string `query:"is_visible" validate:"omitempty,oneof=true false"`

	SortType string `query:"sort_type" validate:"required,oneof=asc desc"`
	SortBy   string `query:"sort_by" validate:"required,oneof=title created_at"`
	Page     int    `query:"page" validate:"required,min=1"`
	Paginate int    `query:"paginate" validate:"required,min=1,max=100"`

	AcceptanceStatInt int

	WithSoftDeleted   bool
	OnlyOwnerOccupied bool
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *ListCommunityTutorRequest) SetDefaults() {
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
		r.SortBy = "title"
	}

	if r.AcceptanceStat != "" {
		switch r.AcceptanceStat {
		case "idle":
			r.AcceptanceStatInt = 1
		case "accepted":
			r.AcceptanceStatInt = 2
		case "rejected":
			r.AcceptanceStatInt = 3
		}
	}
}

type ListCommunityTutorResponse struct {
	Data []ListCommunityTutor `json:"items"`
	Meta Meta                 `json:"meta"`
}

type ListCommunityTutor struct {
	Id                  string    `json:"id"`
	CityId              string    `json:"city_id"`
	ProvinceId          string    `json:"province_id"`
	Title               string    `json:"title"`
	City                string    `json:"city"`
	Province            string    `json:"province"`
	AcceptanceStat      string    `json:"acceptance_status"`
	IsVisible           bool      `json:"is_visible"`
	ImgUrl              *string   `json:"image_url"`
	HourlyRate          float64   `json:"hourly_rate"`
	HourlyRateFormatted string    `json:"hourly_rate_formatted"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type ListCommunityTutorInterestsResponse struct {
	Data []ListCommunityTutorInterests `json:"items"`
	Meta Meta                          `json:"meta"`
}

type ListCommunityTutorInterests struct {
	UserId        string  `json:"user_id"`
	Fname         string  `json:"first_name"`
	Lname         string  `json:"last_name"`
	Email         string  `json:"email"`
	ProfilePicUrl *string `json:"profile_picture_url"`
}

type DeleteCommunityTutorRequest struct {
	UserId string
	Role   string

	Id string `params:"id" validate:"required,ulid"` // crowners.id
}

type ListCommunityTutorInterestsRequest struct {
	UserId string
	Role   string

	Id string `params:"id" validate:"required,ulid,exist=crowners.id"` // crowners.id

	Page     int `query:"page" validate:"required,min=1"`
	Paginate int `query:"paginate" validate:"required,min=1,max=100"`

	WithSoftDeleted bool
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *ListCommunityTutorInterestsRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}
}

type DetailCommunityTutorRequest struct {
	UserId string
	Role   string

	Id string `params:"id" validate:"required,ulid,exist=crowners.id"` // crowners.id

	WithSoftDeleted bool
}

type DetailCommunityTutorResponse struct {
	Id                  string       `json:"id"`
	UserId              string       `json:"user_id"`
	CityId              string       `json:"city_id"`
	ProvinceId          string       `json:"province_id"`
	City                string       `json:"city"`
	Province            string       `json:"province"`
	Title               string       `json:"title"`
	Address             string       `json:"address"`
	Lat                 float64      `json:"latitude"`
	Long                float64      `json:"longitude"`
	About               string       `json:"about"`
	AcceptanceStat      string       `json:"acceptance_status"`
	IsVisible           bool         `json:"is_visible"`
	ImgUrl              *string      `json:"image_url"`
	HourlyRate          float64      `json:"hourly_rate"`
	HourlyRateFormatted string       `json:"hourly_rate_formatted"`
	InterestCount       int64        `json:"interest_counter"`
	Tags                []CrownerTag `json:"tags"`
	CreatedAt           time.Time    `json:"created_at"`
	UpdatedAt           time.Time    `json:"updated_at"`
}
