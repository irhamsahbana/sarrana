package entity

type GetPublicListingReq struct {
	Id string `params:"id" validate:"required,ulid"`
}

type GetPublicListingRes struct {
	Id                 string  `json:"id" db:"id"`
	Title              string  `json:"title" db:"title"`
	Slug               string  `json:"slug"`
	City               string  `json:"city" db:"city"`
	Province           string  `json:"province" db:"province"`
	ImageURL           *string `json:"image_url" db:"image_url"`
	Latitude           float64 `json:"latitude" db:"latitude"`
	Longitude          float64 `json:"longitude" db:"longitude"`
	Description        string  `json:"description" db:"description"`
	CommercialName     string  `json:"commercial_name" db:"commercial_name"`
	CommercialImageURL *string `json:"commercial_image_url" db:"commercial_image_url"`
	ServiceName        string  `json:"service_name" db:"service_name"`
	About              *string `json:"about" db:"about"`
}
