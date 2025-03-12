package entity

import "github.com/lib/pq"

type GetPublicListingReq struct {
	Id string `params:"id" validate:"required,ulid"`

	LatStr string `query:"lat" validate:"latitude"`
	LngStr string `query:"lng" validate:"longitude"`
}

type GetPublicListingResp struct {
	Id           string         `json:"id" db:"id"`
	ServiceId    *string        `json:"service_id" db:"service_id"`
	ServiceName  *string        `json:"service_name" db:"service_name"`
	City         string         `json:"city" db:"city"`
	Province     string         `json:"province" db:"province"`
	Title        string         `json:"title" db:"title"`
	Slug         string         `json:"slug"`
	Hashtags     pq.StringArray `json:"hashtags" db:"hashtags"`
	Price        string         `json:"price" db:"price"`
	PaymentType  string         `json:"payment_type" db:"payment_type"`
	Distance     float64        `json:"distance" db:"distance"`
	Lat          float64        `json:"latitude" db:"latitude"`
	Long         float64        `json:"longitude" db:"longitude"`
	ImageURL     *string        `json:"image_url" db:"image_url"`
	Description  string         `json:"description" db:"description"`
	ClickCounter int            `json:"total_visit" db:"total_visit"`

	CmpId        string   `json:"cmp_id" db:"cmp_id"`
	CmpName      string   `json:"cmp_name" db:"cmp_name"`
	CmpImg       *string  `json:"cmp_image_url" db:"cmp_image_url"`
	CmpAbout     *string  `json:"cmp_about" db:"cmp_about"`
	Phone        *string  `json:"phone,omitempty" db:"phone"`
	Email        *string  `json:"email,omitempty" db:"email"`
	Rating       *float64 `json:"rating" db:"rating"`
	TotalReviews int      `json:"total_reviews" db:"total_reviews"`
	IsCompany    bool     `json:"is_company" db:"is_company"`
}
