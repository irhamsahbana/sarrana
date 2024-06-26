package dto

import (
	"encoding/json"
	"strconv"
	"time"
)

type ListEventRequest struct {
	UserId string
	Role   string

	TimezoneId     string `query:"timezone_id" validate:"omitempty,ulid,exist=timezones.id"`
	CommunityId    string `query:"community_id" validate:"omitempty,ulid,exist=crowners.id"`
	Title          string `query:"title" validate:"omitempty,max=255"`
	EventSchedule  string `query:"event_schedule" validate:"required,oneof=upcoming past all"`
	StartDate      string `query:"start_date" validate:"omitempty,datetime=2006-01-02"`
	EndDate        string `query:"end_date" validate:"omitempty,datetime=2006-01-02"`
	EventType      string `query:"event_type" validate:"required,oneof=community personal"`
	AcceptanceStat string `query:"acceptance_status" validate:"omitempty,oneof=idle accepted rejected"`
	IsVisible      string `query:"is_visible" validate:"omitempty,oneof=true false"`
	SortType       string `query:"sort_type" validate:"required,oneof=asc desc"`
	SortBy         string `query:"sort_by" validate:"required,oneof=title timezone_id date_time price"`

	Page     int `query:"page" validate:"required,min=1"`
	Paginate int `query:"paginate" validate:"required,min=1,max=100"`

	WithSoftDeleted   bool
	OnlyOwnerOccupied bool

	AcceptanceStatInt int
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *ListEventRequest) SetDefaults() {
	if r.EventSchedule == "" {
		r.EventSchedule = "upcoming"
	}

	if r.EventType == "" {
		r.EventType = "personal"
	}

	if AcceptanceStatInt, ok := map[string]int{"idle": 1, "accepted": 2, "rejected": 3}[r.AcceptanceStat]; ok {
		r.AcceptanceStatInt = AcceptanceStatInt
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
func (r *ListEventRequest) CustomValidation() (int, map[string][]string) {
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

type ListPublicEventRequest struct {
	CityId        string `query:"city_id" validate:"omitempty,ulid,exist=cities.id"`
	TimezoneId    string `query:"timezone_id" validate:"omitempty,ulid,exist=timezones.id"`
	CommunityId   string `query:"community_id" validate:"omitempty,ulid,exist=crowners.id"`
	Title         string `query:"title" validate:"omitempty,max=255"`
	StartDate     string `query:"start_date" validate:"omitempty,datetime=2006-01-02"`
	EndDate       string `query:"end_date" validate:"omitempty,datetime=2006-01-02"`
	PriceMin      string `query:"price_min" validate:"omitempty,numeric"`
	PriceMax      string `query:"price_max" validate:"omitempty,numeric"`
	EventType     string `query:"event_type" validate:"required,oneof=community personal"`
	SortType      string `query:"sort_type" validate:"required,oneof=asc desc"`
	SortBy        string `query:"sort_by" validate:"required,oneof=newest latest title"`
	InterestsJSON string `query:"interests" validate:"omitempty,json"`
	Page          int    `query:"page" validate:"required,min=1"`
	Paginate      int    `query:"paginate" validate:"required,min=1,max=100"`

	Interests   []string `json:"interests" validate:"omitempty,unique_in_slice,dive,ulid,exist=interests.id"`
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

	if r.InterestsJSON != "" {
		if err := json.Unmarshal([]byte(r.InterestsJSON), &r.Interests); err != nil {
			r.Interests = make([]string, 0)
		}
	} else {
		r.Interests = make([]string, 0)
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
		err      = error(nil)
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

type ListEventResponse struct {
	Data []ListEvent `json:"items"`
	Meta Meta        `json:"meta"`
}

type ListEvent struct {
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
	Datetime       string    `json:"date_time"`
	Price          float64   `json:"price"`
	PriceFormatted string    `json:"price_formatted"`
	ImgUrl         *string   `json:"image_url"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ListEventPublicResponse struct {
	Data []ListEventPublic `json:"items"`
	Meta Meta              `json:"meta"`
}

type ListEventPublic struct {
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
	Datetime       string    `json:"date_time"`
	Price          float64   `json:"price"`
	PriceFormatted string    `json:"price_formatted"`
	ImgUrl         *string   `json:"image_url"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
