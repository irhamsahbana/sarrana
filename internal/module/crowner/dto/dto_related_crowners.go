package dto

import (
	"encoding/json"

	"github.com/rs/zerolog/log"
)

type RelatedCrownersRequest struct {
	ExcludeId string `query:"exclude_id" validate:"required,ulid"` // CrownerId
	Type      string `query:"type" validate:"oneof=events communities community-tutors"`
	TagIdsStr string `query:"tag_ids" validate:"omitempty,json"`

	TagIds []string
}

func (r *RelatedCrownersRequest) SetDefaults() {
	tagIds := make([]string, 0)
	if r.TagIdsStr != "" {
		err := json.Unmarshal([]byte(r.TagIdsStr), &tagIds)
		if err != nil {
			log.Warn().Err(err).Str("tag_ids", r.TagIdsStr).Msg("dto::RelatedCrownersRequest-SetDefaults failed to unmarshal tag_ids")
		}
	}
	r.TagIds = tagIds
}

type RelatedCrownersResponse struct {
	Items []RelatedCrowner `json:"items"`
}

type RelatedCrowner struct {
	Id             string      `json:"id" db:"id"`
	City           string      `json:"city" db:"city"`
	Province       string      `json:"province" db:"province"`
	Title          string      `json:"title" db:"title"`
	Slug           string      `json:"slug" db:"slug"`
	ImgUrl         *string     `json:"image_url" db:"image_url"`
	Price          *float64    `json:"price" db:"price"`
	PriceFormatted *string     `json:"price_formatted" db:"price_formatted"`
	DateTime       *string     `json:"date_time" db:"date_time"`
	TzId           *string     `json:"timezone_identifier" db:"timezone_identifier"`
	GmtOffset      *string     `json:"gmt_offset" db:"gmt_offset"`
	Tags           []PublicTag `json:"tags"`
}
