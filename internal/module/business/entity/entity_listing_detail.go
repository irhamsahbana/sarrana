package entity

import "time"

type GetListingReq struct {
	UserId string
	Role   string

	Id string `json:"id" validate:"required,ulid"`
}

type GetListingResp struct {
	Id               string  `json:"id" db:"id"`
	BusinessId       *string `json:"business_id,omitempty" db:"business_id"`
	ServiceId        *string `json:"service_id" db:"service_id"`
	CityId           string  `json:"city_id" db:"city_id"`
	ProvinceId       string  `json:"province_id" db:"province_id"`
	City             string  `json:"city" db:"city"`
	Province         string  `json:"province" db:"province"`
	BusinessName     *string `json:"business_name,omitempty" db:"business_name"`
	Title            string  `json:"title" db:"title"`
	Price            float64 `json:"price" db:"price"`
	Desc             string  `json:"description" db:"description"`
	ImgUrl           string  `json:"image_url" db:"image_url"`
	AcceptanceStatus string  `json:"acceptance_status" db:"acceptance_status"`
	Latitude         float64 `json:"latitude" db:"latitude"`
	Longitude        float64 `json:"longitude" db:"longitude"`
	InterestCounter  int64   `json:"interest_counter" db:"interest_counter"`

	Duration  *int64     `json:"duration" db:"duration"`
	StartDate *time.Time `json:"start_date" db:"start_date"`
	EndDate   *time.Time `json:"end_date" db:"end_date"`

	ServiceName *string `json:"service_name" db:"service_name"`
	IsAccepted  *bool   `json:"is_accepted" db:"is_accepted"`
	Tags        []Tag   `json:"tags"`

	ImgFilename *string `json:"-" db:"image_filename"`
}

type Tag struct {
	Id    string `json:"id" db:"id"`
	Title string `json:"title" db:"title"`
}
