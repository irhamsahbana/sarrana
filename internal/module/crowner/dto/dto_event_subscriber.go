package dto

import "time"

type ToggleInterestRequest struct {
	UserId string
	Id     string `param:"id" validate:"required,ulid,exist=crowners.id"`
}

type ToggleInterestResult struct {
	IsInterested   bool   `json:"is_interested"`
	NotificationId string `json:"notification_id"`
}

type ToggleEventRsvpRequest struct {
	UserId string
	Id     string `param:"id" validate:"required,ulid,exist=crowners.id"`
}

type ToggleEventRsvpResult struct {
	IsRsvp         bool   `json:"is_rsvp"`
	NotificationId string `json:"notification_id"`
}

type ListReservedEventRequest struct {
	UserId string

	SortBy   string `query:"sort_by" validate:"required,oneof=oldest latest"`
	Page     int    `query:"page" validate:"required"`
	Paginate int    `query:"paginate" validate:"required"`
}

func (r *ListReservedEventRequest) SetDefaults() {
	if r.SortBy == "" {
		r.SortBy = "latest"
	}
	if r.Page < 1 {
		r.Page = 1
	}
	if r.Paginate < 1 {
		r.Paginate = 10
	}
}

type ListReservedEventResponse struct {
	Items []ListReservedItem `json:"items"`
	Meta  Meta               `json:"meta"`
}

type ListReservedItem struct {
	Id         string    `json:"id" db:"id"`
	CityId     string    `json:"city_id" db:"city_id"`
	ProvinceId string    `json:"province_id" db:"province_id"`
	City       string    `json:"city" db:"city"`
	Province   string    `json:"province" db:"province"`
	Title      string    `json:"title" db:"title"`
	Slug       string    `json:"slug" db:"slug"`
	DateTime   string    `json:"date_time" db:"date_time"`
	TzId       string    `json:"tz_identifier" db:"tz_identifier"`
	GmtOffset  string    `json:"gmt_offset" db:"gmt_offset"`
	ImgUrl     *string   `json:"image_url" db:"image_url"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}
