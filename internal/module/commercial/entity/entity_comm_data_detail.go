package entity

import "time"

type GetCommercialReq struct {
	Id string `params:"id" validate:"ulid"`
}

type GetCommercialRes struct {
	Name            string    `json:"name" db:"name"`
	Address         *string   `json:"address" db:"address"`
	City            string    `json:"city" db:"city"`
	Province        string    `json:"province" db:"province"`
	PhoneNumber     *string   `json:"phone_number" db:"phone_number"`
	BusinessLicense *string   `json:"business_license" db:"business_license"`
	ImageURL        *string   `json:"image_url" db:"image_url"`
	Latitude        *float64  `json:"latitude" db:"latitude"`
	Longitude       *float64  `json:"longitude" db:"longitude"`
	About           *string   `json:"about" db:"about"`
	ServiceId       string    `json:"service_id" db:"service_id"`
	ServiceName     string    `json:"service_name" db:"service_name"`
	IsAccepted      bool      `json:"is_accepted" db:"is_accepted"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}
