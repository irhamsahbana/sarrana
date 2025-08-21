package entity

import (
	"github.com/lib/pq"
)

type GetAdminListingReq struct {
	Id string `params:"id" validate:"ulid"`
}

type GetAdminListingResp struct {
	Id           string  `json:"id" db:"id"`
	BusinessId   string  `json:"business_id" db:"business_id"`
	ServiceId    *string `json:"service_id" db:"service_id"`
	ServiceName  *string `json:"service_name" db:"service_name"`
	IsServiceAcc *bool   `json:"is_service_accepted" db:"is_accepted"`

	CmpName   string  `json:"cmp_name" db:"cmp_name"`
	City      string  `json:"city" db:"city"`
	Province  string  `json:"province" db:"province"`
	Lat       float64 `json:"latitude" db:"latitude"`
	Long      float64 `json:"longitude" db:"longitude"`
	Title     string  `json:"title" db:"title"`
	Desc      *string `json:"description" db:"description"`
	ImgURL    *string `json:"image_url" db:"image_url"`
	AccStatus string  `json:"acceptance_status" db:"acceptance_status"`
	IsCompany bool    `json:"is_company" db:"is_company"`
	IsEdited  bool    `json:"is_edited" db:"is_edited"`
	Duration  *int64  `json:"duration" db:"duration"`
	StartDate *string `json:"start_date" db:"start_date"`
	EndDate   *string `json:"end_date" db:"end_date"`

	CityId         string `json:"city_id" db:"city_id"`
	ProvinceId     string `json:"province_id" db:"province_id"`
	Price          string `json:"price" db:"price"`
	PaymentType    string `json:"payment_type" db:"payment_type"`
	PaymentTypeFmt string `json:"payment_type_formatted" db:"payment_type_formatted"`

	Hashtags    pq.StringArray `json:"hashtags" db:"hashtags"`
	ImgFilename *string        `json:"-" db:"image_filename"`
}

type UpdateAdminListingReq struct {
	Id string `json:"id" validate:"ulid"`

	Title        string   `json:"title" validate:"required"`
	Price        float64  `json:"price" validate:"min=0"`
	PaymentType  string   `json:"payment_type" validate:"required,oneof=per_session per_hour starting_price"`
	Desc         string   `json:"description" validate:"required"`
	ServiceId    *string  `json:"service_id" validate:"omitempty,ulid,exist=business_services.id"`
	ServiceOther *string  `json:"service_other" validate:"omitempty,min=3,max=255"`
	ColorHex     *string  `json:"color_hexadecimal" validate:"omitempty,hexcolor,oneof=#789DBC #FFE3E3 #C9E9D2 #BEAEE2 #FFCACC"`
	CityId       string   `json:"city_id" validate:"ulid,exist=cities.id"`
	Lat          float64  `json:"latitude" validate:"latitude"`
	Lon          float64  `json:"longitude" validate:"longitude"`
	Image        string   `json:"image" validate:"omitempty,base64"`
	Hashtags     []string `json:"hashtags" validate:"required,min=3,max=5,unique_in_slice"`

	// internal use only
	Img         string
	ImgFilename string
}
