package entity

type CommercialProfile struct {
	CityId     string   `json:"city_id" db:"city_id"`
	ProvinceId string   `json:"province_id" db:"province_id"`
	ServiceId  string   `json:"service_id" db:"service_id"`
	Service    string   `json:"service" db:"service"`
	Name       string   `json:"name" db:"name"`
	Address    *string  `json:"address" db:"address"`
	City       string   `json:"city" db:"city"`
	Province   string   `json:"province" db:"province"`
	Phone      *string  `json:"phone_number" db:"phone_number"`
	License    *string  `json:"business_license" db:"business_license"`
	ImgUrl     *string  `json:"image_url" db:"image_url"`
	Lat        *float64 `json:"latitude" db:"latitude"`
	Lng        *float64 `json:"longitude" db:"longitude"`
	About      *string  `json:"about" db:"about"`
	IsAccepted bool     `json:"is_accepted" db:"is_accepted"`

	// internal use
	ImgFIlename *string `db:"image_filename" json:"-"`
}
