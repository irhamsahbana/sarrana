package dto

import (
	"encoding/json"
	"strconv"
	"time"
)

type ListPublicEventRequest struct {
	CityId      string `query:"city_id" validate:"omitempty,ulid,exist=cities.id"`
	TimezoneId  string `query:"timezone_id" validate:"omitempty,ulid,exist=timezones.id"`
	CommunityId string `query:"community_id" validate:"omitempty,ulid,exist=crowners.id"`
	Title       string `query:"title" validate:"omitempty,max=255"`
	StartDate   string `query:"start_date" validate:"omitempty,datetime=2006-01-02"`
	EndDate     string `query:"end_date" validate:"omitempty,datetime=2006-01-02"`
	PriceMin    string `query:"price_min" validate:"omitempty,numeric"`
	PriceMax    string `query:"price_max" validate:"omitempty,numeric"`
	EventType   string `query:"event_type" validate:"omitempty,oneof=community personal"`
	SortType    string `query:"sort_type" validate:"required,oneof=asc desc"`
	SortBy      string `query:"sort_by" validate:"required,oneof=oldest latest title"`
	TagIdsJSON  string `query:"tags" validate:"omitempty,json"`
	Page        int    `query:"page" validate:"required,min=1"`
	Paginate    int    `query:"paginate" validate:"required,min=1,max=100"`

	TagIds      []string `json:"tag_ids" validate:"omitempty,unique_in_slice,dive,ulid"`
	PriceMinNum float64
	PriceMaxNum float64
}

func (r *ListPublicEventRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}

	if r.EventType == "" {
		r.EventType = "personal"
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

func (r *ListPublicEventRequest) CustomValidation() (int, map[string][]string) {
	errors := make(map[string][]string)

	if r.StartDate != "" && r.EndDate == "" {
		errors["end_date"] = append(errors["end_date"], "end_date is required when start_date is provided.")
	}

	if r.StartDate == "" && r.EndDate != "" {
		errors["start_date"] = append(errors["start_date"], "start_date is required when end_date is provided.")
	}

	// start_date must be before end_date and vice versa
	if r.StartDate != "" && r.EndDate != "" {
		startDate, _ := time.Parse("2006-01-02", r.StartDate)
		endDate, _ := time.Parse("2006-01-02", r.EndDate)

		if startDate.After(endDate) {
			errors["start_date"] = append(errors["start_date"], "start_date must be before or equal to end_date.")
			errors["end_date"] = append(errors["end_date"], "end_date must be after or equal to start_date.")
		}
	}

	// convert price to float64
	var (
		priceMin = 0.0
		priceMax = 0.0
		err      error
	)

	if r.PriceMin != "" {
		priceMin, err = strconv.ParseFloat(r.PriceMin, 64)
		if err != nil {
			errors["price_min"] = append(errors["price_min"], "price_min must be a number.")
		}
		r.PriceMinNum = priceMin
	}

	if r.PriceMax != "" {
		priceMax, err = strconv.ParseFloat(r.PriceMax, 64)
		if err != nil {
			errors["price_max"] = append(errors["price_max"], "price_max must be a number.")
		}
		r.PriceMaxNum = priceMax
	}

	if priceMin > priceMax {
		errors["price_min"] = append(errors["price_min"], "price_min must be less than or equal to price_max.")
		errors["price_max"] = append(errors["price_max"], "price_max must be greater than or equal to price_min.")
	}

	if len(errors) > 0 {
		return 400, errors
	}

	errors = nil
	return 0, errors
}

type DetailPublicEventRequest struct {
	Id   string `param:"id" validate:"required,ulid,exist=crowners.id"`
	Slug string `param:"slug"`
}

type DetailPublicEventResponse struct {
}
