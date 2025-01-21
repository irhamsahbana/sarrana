package entity

type GetPublicRegistryReq struct {
	Id string `json:"id" validate:"ulid"`
}

type GetPublicRegistryResp struct {
	Id          string   `json:"id" db:"id"`
	UserId      string   `json:"user_id" db:"user_id"`
	CmpName     string   `json:"cmp_name" db:"cmp_name"`
	About       *string  `json:"about" db:"about"`
	Address     *string  `json:"address" db:"address"`
	Phone       *string  `json:"phone_number" db:"phone_number"`
	Email       *string  `json:"email" db:"email"`
	ImgURL      *string  `json:"image_url" db:"image_url"`
	Lat         *string  `json:"latitude" db:"latitude"`
	Lng         *string  `json:"longitude" db:"longitude"`
	IsCompany   bool     `json:"is_company" db:"is_company"`
	Rating      *float64 `json:"rating" db:"rating"`
	Reviews     *int64   `json:"total_reviews" db:"total_reviews"`
	City        string   `json:"city" db:"city"`
	Province    string   `json:"province" db:"province"`
	ServiceName *string  `json:"service_name" db:"service_name"`
}
