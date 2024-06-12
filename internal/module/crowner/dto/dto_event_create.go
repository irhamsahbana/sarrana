package dto

import (
	"encoding/json"
	"mime/multipart"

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

	TimezoneId     string  `form:"timezone_id" validate:"required,ulid,exist=timezones.id"`
	Datetime       string  `form:"date_time" validate:"required,datetime=2006-01-02T15:04:05Z"`
	Price          float64 `form:"price"`
	TagsJSON       string  `form:"tags" validate:"json"`
	AcceptanceStat string  `form:"acceptance_stat" validate:"required,oneof=accepted pending rejected"`
	AccStat        int64   `form:"acceptance_stat" validate:"required,oneof=accepted pending rejected"`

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

	switch r.AcceptanceStat {
	case "idle":
		r.AccStat = 1
	case "accepted":
		r.AccStat = 2
	case "rejected":
		r.AccStat = 3
	default:
		r.AccStat = 3
	}

}
