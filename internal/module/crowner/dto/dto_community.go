package dto

import (
	"encoding/json"
	"mime/multipart"
	"time"

	"github.com/rs/zerolog/log"
)

type CreateCommunityRequest struct {
	UserId string

	CityId  string                `form:"city_id" validate:"required,ulid,exist=cities.id"`
	Title   string                `form:"title" validate:"required,max=255"`
	Address string                `form:"address" validate:"required,max=255"`
	Lat     float64               `form:"latitude" validate:"required,latitude"`
	Long    float64               `form:"longitude" validate:"required,longitude"`
	About   string                `form:"about" validate:"required"`
	Image   *multipart.FileHeader `form:"image"`
	TagJson string                `form:"tags" validate:"json"`
	Tags    []string              `json:"tags" validate:"min=3,unique_in_slice,dive,ulid,exist=tags.id"`

	ImgUrl      *string
	ImgFilename *string
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *CreateCommunityRequest) SetDefaults() {
	if r.TagJson != "" {
		if err := json.Unmarshal([]byte(r.TagJson), &r.Tags); err != nil {
			log.Warn().Err(err).Any("json", r.TagJson).Msg("failed to unmarshal tags jsonpayload")
			r.Tags = make([]string, 0)
		}
	} else {
		r.Tags = make([]string, 0)
	}
}

type UpdateCommunityRequest struct {
	UserId string
	Role   string

	Id      string                `param:"id" validate:"required,ulid,exist=crowners.id"`
	CityId  string                `form:"city_id" validate:"omitempty,ulid,exist=cities.id"`
	Title   string                `form:"title" validate:"omitempty,max=255"`
	Address string                `form:"address" validate:"omitempty,max=255"`
	Lat     float64               `form:"latitude" validate:"omitempty,latitude"`
	Long    float64               `form:"longitude" validate:"omitempty,longitude"`
	About   string                `form:"about" validate:"omitempty"`
	Image   *multipart.FileHeader `form:"image"`
	TagJson string                `form:"tags" validate:"json"`
	Tags    []string              `json:"tags" validate:"min=3,unique_in_slice,dive,ulid,exist=tags.id"`

	ImgUrl      *string
	ImgFilename *string
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *UpdateCommunityRequest) SetDefaults() {
	if r.TagJson != "" {
		if err := json.Unmarshal([]byte(r.TagJson), &r.Tags); err != nil {
			log.Warn().Err(err).Any("json", r.TagJson).Msg("failed to unmarshal tags jsonpayload")
			r.Tags = make([]string, 0)
		}
	} else {
		r.Tags = make([]string, 0)
	}
}

type ListCommunityRequest struct {
	UserId string
	Role   string

	Title          string `query:"title" validate:"omitempty,max=255"`
	AcceptanceStat string `query:"acceptance_status" validate:"omitempty,oneof=idle accepted rejected"`
	IsVisible      string `query:"is_visible" validate:"omitempty,oneof=true false"`

	SortType string `query:"sort_type" validate:"required,oneof=asc desc"`
	SortBy   string `query:"sort_by" validate:"required,oneof=title created_at"`
	Page     int    `query:"page" validate:"required,min=1"`
	Paginate int    `query:"paginate" validate:"required,min=1,max=100"`

	WithSoftDeleted bool

	AcceptanceStatInt int
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *ListCommunityRequest) SetDefaults() {

	if AcceptanceStatInt, ok := map[string]int{"idle": 1, "accepted": 2, "rejected": 3}[r.AcceptanceStat]; ok {
		r.AcceptanceStatInt = AcceptanceStatInt
	}

	if r.SortType == "" {
		r.SortType = "asc"
	}

	if r.SortBy == "" {
		r.SortBy = "created_at"
	}

	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}
}

type ListCommunityResponse struct {
	Data []ListCommunity `json:"items"`
	Meta Meta            `json:"meta"`
}

type ListCommunity struct {
	Id             string    `json:"id"`
	CityId         string    `json:"city_id"`
	ProvinceId     string    `json:"province_id"`
	Title          string    `json:"title"`
	City           string    `json:"city"`
	Province       string    `json:"province"`
	AcceptanceStat string    `json:"acceptance_status"`
	IsVisible      bool      `json:"is_visible"`
	ImgUrl         *string   `json:"image_url"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type DeleteCommunityRequest struct {
	UserId string
	Role   string

	Id string `param:"id" validate:"required,ulid,exist=crowners.id"`
}

type DetailCommunityRequest struct {
	UserId string
	Role   string

	Id string `param:"id" validate:"required,ulid,exist=crowners.id"`

	WithSoftDeleted bool
}

type DetailCommunityResponse struct {
	Id              string               `json:"id"`
	CityId          string               `json:"city_id"`
	ProvinceId      string               `json:"province_id"`
	City            string               `json:"city"`
	Province        string               `json:"province"`
	Title           string               `json:"title"`
	Address         string               `json:"address"`
	Lat             float64              `json:"latitude"`
	Long            float64              `json:"longitude"`
	About           string               `json:"about"`
	AcceptanceStat  string               `json:"acceptance_status"`
	IsVisible       bool                 `json:"is_visible"`
	ImgUrl          *string              `json:"image_url"`
	FollowerCounter int64                `json:"follower_counter"`
	Tags            []DetailCommunityTag `json:"tags"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
}

type DetailCommunityTag struct {
	Id    string `json:"id"`
	Title string `json:"title"`
}

type ListCommunityFollowersRequest struct {
	UserId string
	Role   string

	Id string `param:"id" validate:"required,ulid,exist=crowners.id"`

	Page     int `query:"page" validate:"required,min=1"`
	Paginate int `query:"paginate" validate:"required,min=1,max=100"`

	WithSoftDeleted bool
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *ListCommunityFollowersRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}
}

type ListCommunityFollowersResponse struct {
	Data []ListCommunityFollower `json:"items"`
	Meta Meta                    `json:"meta"`
}

type ListCommunityFollower struct {
	UserId string  `json:"user_id"`
	Fname  string  `json:"first_name"`
	Lname  string  `json:"last_name"`
	Email  string  `json:"email"`
	ImgUrl *string `json:"image_url"`
}
