package entity

type GetAdminRegistryReq struct {
	Id string `params:"id" validate:"ulid"`
}

type GetAdminRegistryResp struct {
	Id             string  `json:"id" db:"id"`
	Name           string  `json:"name" db:"name"`
	Address        *string `json:"address" db:"address"`
	City           string  `json:"city" db:"city"`
	Province       string  `json:"province" db:"province"`
	Email          string  `json:"email" db:"email"`
	Phone          *string `json:"phone_number" db:"phone_number"`
	BusinessNumber *string `json:"business_number" db:"business_number"`
	LicenseURL     *string `json:"license_url" db:"license_url"`
	DocumentURL    *string `json:"document_url" db:"document_url"`
	AccStatus      string  `json:"acceptance_status" db:"acceptance_status"`
	ImgURL         *string `json:"image_url" db:"image_url"`
	Lat            *string `json:"latitude" db:"latitude"`
	Lng            *string `json:"longitude" db:"longitude"`
	About          *string `json:"about" db:"about"`
}
