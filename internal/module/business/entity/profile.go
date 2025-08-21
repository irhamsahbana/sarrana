package entity

type Profile struct {
	CityId       string  `json:"city_id" db:"city_id"`
	ProvinceId   string  `json:"province_id" db:"province_id"`
	ServiceId    *string `json:"service_id" db:"service_id"`
	ServiceName  *string `json:"service_name" db:"service_name"`
	IsServiceAcc *bool   `json:"is_service_accepted" db:"is_service_accepted"`
	City         string  `json:"city" db:"city"`
	Province     string  `json:"province" db:"province"`

	Name     string  `json:"name" db:"name"`
	FName    string  `json:"first_name" db:"first_name"`
	LName    string  `json:"last_name" db:"last_name"`
	Username *string `json:"username" db:"username"`
	Address  *string `json:"address" db:"address"`
	About    *string `json:"about" db:"about"`

	Phone                 *string  `json:"phone_number" db:"phone_number"`
	PhoneNumberVerifiedAt *string  `json:"phone_number_verified_at" db:"phone_number_verified_at"`
	Email                 string   `json:"email" db:"email"`
	EmailVerifiedAt       *string  `json:"email_verified_at" db:"email_verified_at"`
	IsCompany             bool     `json:"is_company" db:"is_company"`
	BusinessNumber        *string  `json:"business_number" db:"business_number"`
	ImgURL                *string  `json:"image_url" db:"image_url"`
	LicenseURL            *string  `json:"license_url" db:"license_url"`
	DocURL                *string  `json:"document_url" db:"document_url"`
	Lat                   *float64 `json:"latitude" db:"latitude"`
	Lng                   *float64 `json:"longitude" db:"longitude"`

	Rating       *float64 `json:"rating" db:"rating"`
	TotalReviews int64    `json:"total_reviews" db:"total_reviews"`

	// internal use
	ImgFilename     *string `db:"image_filename" json:"-"`
	LicenseFilename *string `db:"business_license_filename" json:"-"`
	DocFilename     *string `db:"document_filename" json:"-"`
}
