package entity

import "codebase-app/pkg/errmsg"

type CreateListingReq struct {
	UserId      string   `validate:"ulid"`
	Title       string   `json:"title" validate:"required"`
	Price       float64  `json:"price" validate:"min=0"`
	PaymentType string   `json:"payment_type" validate:"required,oneof=per_session per_hour starting_price"`
	Description string   `json:"description" validate:"required"`
	CityId      string   `json:"city_id" validate:"ulid,exist=cities.id"`
	ServiceId   string   `json:"service_id" validate:"ulid,exist=business_services.id"`
	Latitude    *float64 `json:"latitude" validate:"latitude"`
	Longitude   *float64 `json:"longitude" validate:"longitude"`
	Img         string   `json:"image" validate:"base64"`
	IsDirect    bool     `json:"is_direct"`
	Duration    int64    `json:"duration" validate:"required"`
	Hashtags    []string `json:"hashtags" validate:"required,min=3,max=5,unique_in_slice"`
	Boosters    []string `json:"boosters" validate:"omitempty,unique_in_slice,dive,oneof=color uplifter premium"`
	ColorHex    *string  `json:"color_hexadecimal" validate:"omitempty,hexcolor,oneof=#258ad8 #d87925 #e9e1d3"`

	// internal use only
	IsHasColorBooster bool
	ImgURL            string
	ImgFilename       string
	IsSafeGuardError  bool
	EmbeddedData      *string
}

func (r *CreateListingReq) RemoveImage() {
	r.Img = ""
}

func (r *CreateListingReq) Validate() error {
	for _, booster := range r.Boosters {
		if booster == "color" || booster == "premium" {
			r.IsHasColorBooster = true
			break
		}
	}

	if !r.IsHasColorBooster && r.ColorHex != nil {
		return errmsg.NewHttpErrors(400).Add("color_hexadecimal", "color_hexadecimal is not allowed without color booster or premium booster")
	}

	if r.IsHasColorBooster && r.ColorHex == nil {
		return errmsg.NewHttpErrors(400).Add("color_hexadecimal", "color_hexadecimal is required when color booster or premium booster is selected")
	}

	return nil
}

type UpdateAcceptanceStatusReq struct {
	Id               string `json:"id" validate:"ulid"`
	AcceptanceStatus string `json:"acceptance_status" validate:"oneof=idle accepted rejected"`
}

type UpdateListingReq struct {
	UserId string

	Id string `json:"id" validate:"ulid"`

	Title       string   `json:"title" validate:"required"`
	Price       float64  `json:"price" validate:"min=0"`
	PaymentType string   `json:"payment_type" validate:"required,oneof=per_session per_hour starting_price"`
	Desc        string   `json:"description" validate:"required"`
	CityId      string   `json:"city_id" validate:"ulid,exist=cities.id"`
	ServiceId   string   `json:"service_id" validate:"ulid,exist=business_services.id"`
	Lat         float64  `json:"latitude" validate:"latitude"`
	Lon         float64  `json:"longitude" validate:"longitude"`
	Image       string   `json:"image" validate:"omitempty,base64"`
	Hashtags    []string `json:"hashtags" validate:"required,min=3,max=5,unique_in_slice"`

	// internal use only
	Img              string
	ImgFilename      string
	IsSafeGuardError bool
	EmbeddedData     *string
}

func (r *UpdateListingReq) RemoveImage() {
	r.Image = ""
}

type DirectPublishResult struct {
	PaymentId string                 `json:"payment_id"`
	ListingId string                 `json:"listing_id"`
	Duration  int64                  `json:"duration"`
	UserEmail string                 `json:"user_email"`
	Name      string                 `json:"name"`
	Price     float64                `json:"price"`
	Boosters  []DirectPublishBooster `json:"boosters"`
	TaxAmount *TaxAmount             `json:"tax_amount"`
}

type TaxAmount struct {
	Name  string
	Price int64
}

type DirectPublishBooster struct {
	Name  string  `json:"name" db:"name"`
	Price float64 `json:"price" db:"price"`
}
