package dto

import (
	"time"
)

type ListPubEventRequest struct {
	UserId string
	Role   string

	TimezoneId    string `query:"timezone_id" validate:"omitempty,ulid,exist=timezones.id"`
	CommunityId   string `query:"community_id" validate:"omitempty,ulid,exist=crowners.id"`
	Title         string `query:"title" validate:"omitempty,max=255"`
	EventSchedule string `query:"event_schedule" validate:"required,oneof=upcoming past all"`
	StartDate     string `query:"start_date" validate:"omitempty,datetime=2006-01-02"`
	EndDate       string `query:"end_date" validate:"omitempty,datetime=2006-01-02"`
	EventType     string `query:"event_type" validate:"required,oneof=community personal"`
	SortType      string `query:"sort_type" validate:"required,oneof=asc desc"`
	SortBy        string `query:"sort_by" validate:"required,oneof=title timezone_id date_time price"`

	Page     int `query:"page" validate:"required,min=1"`
	Paginate int `query:"paginate" validate:"required,min=1,max=100"`

	WithSoftDeleted bool
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *ListPubEventRequest) SetDefaults() {
	if r.EventSchedule == "" {
		r.EventSchedule = "upcoming"
	}

	if r.EventType == "" {
		r.EventType = "personal"
	}

	if r.SortType == "" {
		r.SortType = "asc"
	}

	if r.SortBy == "" {
		r.SortBy = "date_time"
	}

	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}
}

// CustomValidation custom validation for the request.
// this function will be called after the default validation.
func (r *ListPubEventRequest) CustomValidation() (int, map[string][]string) {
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

	if len(errors) > 0 {
		return 400, errors
	}

	errors = nil
	return 0, errors
}

type ListPubEventResponse struct {
	Data []ListPubEvent `json:"items"`
	Meta Meta           `json:"meta"`
}

type ListPubEvent struct {
	Id             string    `json:"id"`
	CityId         string    `json:"city_id"`
	ProvinceId     string    `json:"province_id"`
	TimezoneId     string    `json:"timezone_id"`
	CommunityId    *string   `json:"community_id"`
	City           string    `json:"city"`
	Province       string    `json:"province"`
	TzId           string    `json:"timezone_identifier"`
	GmtOffset      string    `json:"gmt_offset"`
	CommunityName  *string   `json:"community_name"`
	Title          string    `json:"title"`
	AcceptanceStat string    `json:"acceptance_status"`
	IsVisible      bool      `json:"is_visible"`
	Datetime       time.Time `json:"date_time"`
	Price          string    `json:"price"`
	ImgUrl         *string   `json:"image_url"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
