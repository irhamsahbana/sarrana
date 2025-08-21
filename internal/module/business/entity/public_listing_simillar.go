package entity

type GetPublicSimillarListingsReq struct {
	Id string `query:"id" validate:"ulid"`
}

type GetPublicSimillarListingsResp struct {
	Items []PublicSimillarListing `json:"items"`
}

type PublicSimillarListing struct {
	Id string `json:"id" db:"id"`

	CmpName      string   `json:"cmp_name" db:"cmp_name"`
	CmpImgURL    *string  `json:"cmp_image_url" db:"cmp_image_url"`
	Rating       *float64 `json:"rating" db:"rating"`
	TotalReviews int      `json:"total_reviews" db:"total_reviews"`
	IsCompany    bool     `json:"is_company" db:"is_company"`

	BusinessId string   `json:"business_id" db:"business_id"`
	Title      string   `json:"title" db:"title"`
	Slug       string   `json:"slug"`
	Desc       string   `json:"description" db:"description"`
	ImgURL     *string  `json:"image_url" db:"image_url"`
	Price      float64  `json:"price" db:"price"`
	City       string   `json:"city" db:"city"`
	Province   string   `json:"province" db:"province"`
	Similarity *float64 `json:"-" db:"similarity"`
}
