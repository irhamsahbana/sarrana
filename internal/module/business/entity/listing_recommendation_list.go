package entity

import "github.com/shopspring/decimal"

type GetListingRecommendationsReq struct {
	UserId string `json:"user_id" validate:"omitempty,ulid"`
}

type GetListingRecommendationsResp struct {
	Items []ListingRecommendationItem `json:"items"`
}

type ListingRecommendationItem struct {
	// listing
	Id string `json:"id" db:"id"`

	// business
	CompanyName   string   `json:"company_name" db:"company_name"` // if personal, using username
	CompanyImgURL *string  `json:"company_image_url" db:"company_image_url"`
	IsCompany     bool     `json:"is_company" db:"is_company"`
	Rating        *float64 `json:"rating" db:"rating"`
	TotalReviews  int64    `json:"total_reviews" db:"total_reviews"`

	// listing
	Title         string          `json:"title" db:"title"`
	Price         decimal.Decimal `json:"price" db:"price"`
	Slug          string          `json:"slug" db:"slug"`
	ListingImgURL *string         `json:"listing_image_url" db:"listing_image_url"`

	// similarity
	Similarity *float64 `json:"-" db:"similarity"`
}
