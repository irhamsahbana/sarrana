package dto

import (
	"encoding/json"
	"mime/multipart"
	"time"

	"github.com/rs/zerolog/log"
)

type CreatePubEventRequest struct {
	UserId string

	CityId      string                `form:"city_id" validate:"required,ulid,exist=cities.id"`
	CommunityId *string               `form:"community_id" validate:"omitnil,ulid,exist=crowners.id"`
	Title       string                `form:"title" validate:"required,max=255"`
	Address     string                `form:"address" validate:"required,max=255"`
	Lat         float64               `form:"latitude" validate:"required,latitude"`
	Long        float64               `form:"longitude" validate:"required,longitude"`
	About       string                `form:"about" validate:"required"`
	Image       *multipart.FileHeader `form:"image"`

	TimezoneId string  `form:"timezone_id" validate:"required,ulid,exist=timezones.id"`
	Datetime   string  `form:"date_time" validate:"required,datetime=2006-01-02T15:04:05Z"`
	Price      float64 `form:"price"`
	TagsJSON   string  `form:"tags" validate:"json"`

	Tags []string `json:"tags" validate:"min=3,unique_in_slice,dive,ulid,exist=tags.id"`

	ImgUrl      *string
	ImgFilename *string
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *CreatePubEventRequest) SetDefaults() {
	if r.TagsJSON != "" {
		if err := json.Unmarshal([]byte(r.TagsJSON), &r.Tags); err != nil {
			log.Error().Err(err).Any("json", r.TagsJSON).Msg("failed to unmarshal tags jsonpayload")
			r.Tags = make([]string, 0)
		}
	} else {
		r.Tags = make([]string, 0)
	}
}

type ListPubEventRequest struct {
	UserId string

	TimezoneId    string `query:"timezone_id" validate:"omitempty,ulid,exist=timezones.id"`
	Title         string `query:"title" validate:"omitempty,max=255"`
	EventSchedule string `query:"event_schedule" validate:"required,oneof=upcoming past all"`
	StartDate     string `query:"start_date" validate:"omitempty,datetime=2006-01-02"`
	EndDate       string `query:"end_date" validate:"omitempty,datetime=2006-01-02"`
	EventType     string `query:"event_type" validate:"required,oneof=community personal"`
	SortType      string `query:"sort_type" validate:"required,oneof=asc desc"`
	SortBy        string `query:"sort_by" validate:"required,oneof=created_at title price"`

	WithSoftDeleted bool
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *ListPubEventRequest) SetDefaults() {
	if r.EventSchedule == "" {
		r.EventSchedule = "upcoming"
	}

	if r.SortType == "" {
		r.SortType = "desc"
	}

	if r.SortBy == "" {
		r.SortBy = "created_at"
	}
}

type ListPubEventResponse struct {
	Data []ListPubEvent `json:"items"`
	Meta Meta           `json:"meta"`
}

type ListPubEvent struct {
	Id               string    `json:"id"`
	CommunityId      *string   `json:"community_id"`
	CommunityName    *string   `json:"community_name"`
	Title            string    `json:"title"`
	City             string    `json:"city"`
	Province         string    `json:"province"`
	AcceptanceStatus string    `json:"acceptance_status"`
	IsVisible        bool      `json:"is_visible"`
	Datetime         time.Time `json:"date_time"`
	Price            float64   `json:"price"`
	ImageUrl         string    `json:"image_url"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type DetailPubEventRequest struct {
	UserId string
	Role   string

	EventId string `params:"id" validate:"required,ulid"`

	WithSoftDeleted bool
}

type DetailPubEventResponse struct {
	Id             string  `json:"id"`
	Title          string  `json:"title"`
	CityId         string  `json:"city_id"`
	ProvinceId     string  `json:"province_id"`
	City           string  `json:"city"`
	Province       string  `json:"province"`
	Address        string  `json:"address"`
	Lat            float64 `json:"latitude"`
	Long           float64 `json:"longitude"`
	About          string  `json:"about"`
	AcceptanceStat string  `json:"acceptance_status"`
	IsVisible      bool    `json:"is_visible"`
	ImageUrl       *string `json:"image_url"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`

	TimezoneId  string `json:"timezone_id"`
	TzId        string `json:"tz_identifier"`
	GmtOffset   string `json:"gmt_offset"`
	Datetime    string `json:"date_time"`
	RsvpCounter int    `json:"rsvp_counter"`
	IntCounter  int    `json:"interest_counter"`
	Price       string `json:"price"`

	Tags []DetailPubEventTag `json:"tags"`
}

type DetailPubEventTag struct {
	Id    string `json:"id"`
	Title string `json:"title"`
}

type UpdatePubEventRequest struct {
	UserId string

	EventId string                `params:"id" validate:"required,ulid,exist=crowners.id"`
	CityId  string                `form:"city_id" validate:"required,ulid,exist=cities.id"`
	Title   string                `form:"title" validate:"required,max=255"`
	Address string                `form:"address" validate:"required,max=255"`
	Lat     float64               `form:"latitude" validate:"required,latitude"`
	Long    float64               `form:"longitude" validate:"required,longitude"`
	About   string                `form:"about" validate:"required"`
	Image   *multipart.FileHeader `form:"image"`

	TimezoneId string  `form:"timezone_id" validate:"required,ulid,exist=timezones.id"`
	Datetime   string  `form:"date_time" validate:"required,datetime=2006-01-02T15:04:05Z"`
	Price      float64 `form:"price"`
	TagsJSON   string  `form:"tags" validate:"required,json"`

	Tags []string `validate:"min=3,unique_in_slice,dive,ulid,exist=tags.id"`

	ImgUrl      *string
	ImgFilename *string
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *UpdatePubEventRequest) SetDefaults() {
	if r.TagsJSON != "" {
		if err := json.Unmarshal([]byte(r.TagsJSON), &r.Tags); err != nil {
			log.Error().Err(err).Any("json", r.TagsJSON).Msg("failed to unmarshal tags jsonpayload")
			r.Tags = make([]string, 0)
		}
	} else {
		r.Tags = make([]string, 0)
	}
}

type DeletePubEventRequest struct {
	UserId string

	EventId string `params:"id" validate:"required,ulid,exist=crowners.id"`
}

type UpdatePubEventVisibilityRequest struct {
	UserId     string
	EventId    string `params:"id" validate:"required,ulid,exist=crowners.id"`
	Visibility bool   `json:"visibility"`
}

type DeleteEventRequest struct {
	UserId  string
	EventId string `params:"id" validate:"required,ulid"`
}
