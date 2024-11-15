package entity

type UpdateCommProfileReq struct {
	UserId string

	CityId    string  `json:"city_id" validate:"ulid,exist=cities.id"`
	ServiceId string  `json:"service_id" validate:"ulid,exist=commercial_services.id"`
	Name      string  `json:"name" validate:"required"`
	Address   string  `json:"address" validate:"required"`
	Phone     string  `json:"phone_number" validate:"required"`
	License   string  `json:"business_license"`
	Lat       float64 `json:"latitude" validate:"latitude"`
	Lng       float64 `json:"longitude" validate:"longitude"`
	About     string  `json:"about" validate:"required"`
	Img       string  `json:"image" validate:"omitempty,base64"`

	// internal use
	ImgName string
	ImgUrl  string
}

func (r *UpdateCommProfileReq) RemoveImage() {
	r.Img = ""
}
