package entity

type GetAdminListingReq struct {
	Id string `json:"id" validate:"ulid"`
}

type GetAdminListingResp struct {
}
