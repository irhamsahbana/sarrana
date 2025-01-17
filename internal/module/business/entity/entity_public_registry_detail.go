package entity

type GetPublicRegistryReq struct {
	Id string `json:"id" validate:"ulid"`
}

type GetPublicRegistryResp struct {
	Id      string  `json:"id" db:"id"`
	CmpName string  `json:"cmp_name" db:"cmp_name"`
	About   *string `json:"about" db:"about"`
	Address *string `json:"address" db:"address"`
	Phone   *string `json:"phone_number" db:"phone_number"`
	Email   *string `json:"email" db:"email"`
	ImgURL  *string `json:"image_url" db:"image_url"`
	Lat     *string `json:"latitude" db:"latitude"`
	Lng     *string `json:"longitude" db:"longitude"`
}
