package entity

import "time"

type GetListingReq struct {
	UserId string
	Role   string

	Id string `json:"id" validate:"required,ulid"`
}

type GetListingResp struct {
	Id               string  `json:"id" db:"id"`
	CommercialId     *string `json:"commercial_id,omitempty" db:"commercial_id"`
	ServiceId        string  `json:"service_id" db:"service_id"`
	CityId           string  `json:"city_id" db:"city_id"`
	ProvinceId       string  `json:"province_id" db:"province_id"`
	City             string  `json:"city" db:"city"`
	Province         string  `json:"province" db:"province"`
	CommercialName   *string `json:"commercial_name,omitempty" db:"commercial_name"`
	Title            string  `json:"title" db:"title"`
	Desc             string  `json:"description" db:"description"`
	ImgUrl           string  `json:"image_url" db:"image_url"`
	AcceptanceStatus string  `json:"acceptance_status" db:"acceptance_status"`
	Latitude         float64 `json:"latitude" db:"latitude"`
	Longitude        float64 `json:"longitude" db:"longitude"`
	IsPublished      bool    `json:"is_published" db:"is_published"`
	InterestCounter  int64   `json:"interest_counter" db:"interest_counter"`

	Duration  *int64     `json:"duration" db:"duration"`
	StartDate *time.Time `json:"start_date" db:"start_date"`
	EndDate   *time.Time `json:"end_date" db:"end_date"`

	ServiceName string `json:"service_name" db:"service_name"`
	IsAccepted  bool   `json:"is_accepted" db:"is_accepted"`

	ImgFilename *string `json:"-" db:"image_filename"`
}
