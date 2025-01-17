package entity

type GetAdminListingReq struct {
	Id string `params:"id" validate:"ulid"`
}

type GetAdminListingResp struct {
	Id                string  `json:"id" db:"id"`
	CityId            string  `json:"city_id" db:"city_id"`
	ProvinceId        string  `json:"province_id" db:"province_id"`
	ServiceId         *string `json:"service_id" db:"service_id"`
	City              string  `json:"city" db:"city"`
	Province          string  `json:"province" db:"province"`
	Lat               float64 `json:"latitude" db:"latitude"`
	Long              float64 `json:"longitude" db:"longitude"`
	ServiceName       *string `json:"service_name" db:"service_name"`
	IsServiceAccepted *bool   `json:"is_service_accepted" db:"is_accepted"`
	Title             string  `json:"title" db:"title"`
	Desc              *string `json:"description" db:"description"`
	ImgURL            *string `json:"image_url" db:"image_url"`
	AccStatus         string  `json:"acceptance_status" db:"acceptance_status"`
	IsEdited          bool    `json:"is_edited" db:"is_edited"`
	Duration          *int64  `json:"duration" db:"duration"`
	StartDate         *string `json:"start_date" db:"start_date"`
	EndDate           *string `json:"end_date" db:"end_date"`
}
