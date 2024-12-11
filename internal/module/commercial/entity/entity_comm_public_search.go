package entity

type GetPublicSearchReq struct {
	Query string `query:"query" validate:"required,min=3"`
}

type GetPublicSearchResp struct {
	Id             string `json:"id" db:"id"`
	Title          string `json:"title" db:"title"`
	Slug           string `json:"slug"`
	City           string `json:"city" db:"city"`
	Province       string `json:"province" db:"province"`
	ImageURL       string `json:"image_url" db:"image_url"`
	ServiceName    string `json:"service_name" db:"service_name"`
	CommercialName string `json:"commercial_name" db:"commercial_name"`
}
