package dto

import "strconv"

type GlobalSearchRequest struct {
	Query  string `query:"query" validate:"required"`
	LatStr string `query:"lat" validate:"omitempty,latitude"`
	LngStr string `query:"lng" validate:"omitempty,longitude"`
	RadStr string `query:"rad" validate:"omitempty,numeric"`

	Rad float64
}

func (r *GlobalSearchRequest) CustomValidation() (int, map[string][]string) {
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

type GlobalSearchResponse struct {
	Related         []RelatedGlobalSearch `json:"related"`
	Events          int64                 `json:"events" db:"events"`
	Communities     int64                 `json:"communities" db:"communities"`
	CommunityTutors int64                 `json:"community_tutors" db:"community_tutors"`
}

type RelatedGlobalSearch struct {
	Id                   string `json:"id" db:"id"`
	Slug                 string `json:"slug" db:"slug"`
	Title                string `json:"title" db:"title"`
	ListingType          string `json:"listing_type" db:"listing_type"`
	ListingTypeFormatted string `json:"listing_type_formatted" db:"listing_type_formatted"`
}
