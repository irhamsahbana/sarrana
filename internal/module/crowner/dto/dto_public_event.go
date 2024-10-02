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
	TagIdsJSON  string `query:"tag_ids" validate:"omitempty,json"`
	Page        int    `query:"page" validate:"required,min=1"`
	Paginate    int    `query:"paginate" validate:"required,min=1,max=100"`

	LatStr string `query:"lat" validate:"omitempty,latitude"`
	LngStr string `query:"lng" validate:"omitempty,longitude"`
	RadStr string `query:"rad" validate:"omitempty,numeric,gt=0"` // Radius in kilometers

	TagIds      []string `json:"tag_ids" validate:"omitempty,unique_in_slice,dive,ulid"`
	PriceMinNum float64
	PriceMaxNum float64
	Rad         int
}

func (r *ListPublicEventRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}

	if r.SortType == "" {
		r.SortType = "desc"
	}

	if r.SortBy == "" {
		r.SortBy = "latest"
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
	if r.PriceMin != "" {
		priceMin, err := strconv.ParseFloat(r.PriceMin, 64)
		if err != nil {
			errors["price_min"] = append(errors["price_min"], "price_min must be a number.")
		}
		r.PriceMinNum = priceMin
	}

	if r.PriceMax != "" {
		priceMax, err := strconv.ParseFloat(r.PriceMax, 64)
		if err != nil {
			errors["price_max"] = append(errors["price_max"], "price_max must be a number.")
		}
		r.PriceMaxNum = priceMax
	}

	if r.RadStr != "" {
		rad, err := strconv.Atoi(r.RadStr)
		if err != nil {
			errors["rad"] = append(errors["rad"], "rad must be a number.")
		}
		r.Rad = rad

		if rad <= 0 {
			errors["rad"] = append(errors["rad"], "rad must be greater than 0.")
		}
	}

	if r.LatStr != "" || r.LngStr != "" || r.RadStr != "" {
		if r.LatStr == "" {
			errors["lat"] = append(errors["lat"], "lat is required when lng or rad are provided.")
		}

		if r.LngStr == "" {
			errors["lng"] = append(errors["lng"], "lng is required when lat or rad are provided.")
		}

		if r.RadStr == "" {
			errors["rad"] = append(errors["rad"], "rad is required when lat and lng are provided.")
		}
	}

	if len(errors) > 0 {
		return 400, errors
	}

	errors = nil
	return 0, errors
}

type ListEventPublicResponse struct {
	Items []ListEventPublic `json:"items"`
	Meta  Meta              `json:"meta"`
}

type ListEventPublic struct {
	Id             string      `json:"id"`
	CityId         string      `json:"city_id"`
	ProvinceId     string      `json:"province_id"`
	TimezoneId     string      `json:"timezone_id"`
	CommunityId    *string     `json:"community_id"`
	City           string      `json:"city"`
	Province       string      `json:"province"`
	TzId           string      `json:"timezone_identifier"`
	GmtOffset      string      `json:"gmt_offset"`
	Latitude       float64     `json:"latitude"`
	Longitude      float64     `json:"longitude"`
	CommunityName  *string     `json:"community_name"`
	Title          string      `json:"title"`
	Datetime       string      `json:"date_time"`
	Price          float64     `json:"price"`
	PriceFormatted string      `json:"price_formatted"`
	Slug           string      `json:"slug"`
	ImgUrl         *string     `json:"image_url"`
	Tags           []PublicTag `json:"tags"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

type DetailPublicEventRequest struct {
	Id string `params:"id" validate:"required,ulid"`
}

type DetailPublicEventResponse struct {
	Id             string      `json:"id" db:"id"`
	UserId         string      `json:"user_id" db:"user_id"`
	CityId         string      `json:"city_id" db:"city_id"`
	ProvinceId     string      `json:"province_id" db:"province_id"`
	CommunityId    *string     `json:"community_id" db:"community_id"`
	CommunityName  *string     `json:"community_name" db:"community_name"`
	CommunitySlug  *string     `json:"community_slug" db:"community_slug"`
	HostId         string      `json:"host_id" db:"host_id"`
	HostName       string      `json:"host_name" db:"host_name"`
	HostPicUrl     *string     `json:"host_picture_url" db:"host_picture_url"`
	Title          string      `json:"title" db:"title"`
	City           string      `json:"city" db:"city"`
	Province       string      `json:"province" db:"province"`
	Address        string      `json:"address" db:"address"`
	Latitude       float64     `json:"latitude" db:"latitude"`
	Longitude      float64     `json:"longitude" db:"longitude"`
	About          string      `json:"about" db:"about"`
	ImgUrl         *string     `json:"image_url" db:"image_url"`
	DateTime       string      `json:"date_time" db:"date_time"`
	TzId           string      `json:"tz_identifier" db:"tz_identifier"`
	GmtOffset      string      `json:"gmt_offset" db:"gmt_offset"`
	Price          float64     `json:"price" db:"price"`
	PriceFormatted string      `json:"price_formatted"`
	Slug           string      `json:"slug" db:"slug"`
	Tags           []PublicTag `json:"tags"`
	CreatedAt      time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at" db:"updated_at"`
}
