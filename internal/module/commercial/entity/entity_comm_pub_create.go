package entity

type CreateCommListingReq struct {
	UserId      string   `validate:"ulid"`
	Title       string   `json:"title" validate:"required"`
	Description string   `json:"description" validate:"required"`
	CityId      string   `json:"city_id" validate:"ulid,exist=cities.id"`
	Latitude    *float64 `json:"latitude" validate:"latitude"`
	Longitude   *float64 `json:"longitude" validate:"longitude"`
	Img         string   `json:"image" validate:"base64"`

	// internal use only
	ImgURL      string
	ImgFilename string
}

func (r *CreateCommListingReq) RemoveImage() {
	r.Img = ""
}

type UpdateAcceptanceStatusReq struct {
	Id               string `json:"id" validate:"ulid"`
	AcceptanceStatus string `json:"acceptance_status" validate:"oneof=idle accepted rejected"`
}

type UpdateCommListingReq struct {
	UserId string

	Id string `json:"id" validate:"ulid"`

	Title  string   `json:"title" validate:"required"`
	Desc   string   `json:"description" validate:"required"`
	CityId string   `json:"city_id" validate:"ulid,exist=cities.id"`
	Lat    *float64 `json:"latitude" validate:"latitude"`
	Lon    *float64 `json:"longitude" validate:"longitude"`
	Image  string   `json:"image" validate:"omitempty,base64"`

	// internal use only
	Img         string
	ImgFilename string
}

func (r *UpdateCommListingReq) RemoveImage() {
	r.Image = ""
}

type DirectPublishResult struct {
	PaymentId string  `json:"payment_id"`
	ListingId string  `json:"listing_id"`
	Duration  int     `json:"duration"`
	UserEmail string  `json:"user_email"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
}
