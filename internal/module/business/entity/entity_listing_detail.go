package entity

import (
	"time"

	"github.com/lib/pq"
)

type GetListingReq struct {
	UserId string
	Role   string

	Id string `json:"id" validate:"required,ulid"`
}

type GetListingResp struct {
	Id               string  `json:"id" db:"id"`
	BusinessId       *string `json:"business_id,omitempty" db:"business_id"`
	CityId           string  `json:"city_id" db:"city_id"`
	ProvinceId       string  `json:"province_id" db:"province_id"`
	City             string  `json:"city" db:"city"`
	Province         string  `json:"province" db:"province"`
	BusinessName     *string `json:"business_name,omitempty" db:"business_name"`
	Title            string  `json:"title" db:"title"`
	Price            string  `json:"price" db:"price"`
	PaymentType      string  `json:"payment_type" db:"payment_type"`
	Desc             string  `json:"description" db:"description"`
	ImgUrl           string  `json:"image_url" db:"image_url"`
	AcceptanceStatus string  `json:"acceptance_status" db:"acceptance_status"`
	Latitude         float64 `json:"latitude" db:"latitude"`
	Longitude        float64 `json:"longitude" db:"longitude"`
	InterestCounter  int64   `json:"interest_counter" db:"interest_counter"`

	Duration  *int64     `json:"duration" db:"duration"`
	StartDate *time.Time `json:"start_date" db:"start_date"`
	EndDate   *time.Time `json:"end_date" db:"end_date"`

	Hashtags pq.StringArray `json:"hashtags" db:"hashtags"`

	ImgFilename *string `json:"-" db:"image_filename"`
}
