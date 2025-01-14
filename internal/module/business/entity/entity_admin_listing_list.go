package entity

import "codebase-app/pkg/types"

type GetAdminListingsReq struct {
	Title     string `query:"title" validate:"omitempty,min=3"`
	AccStatus string `query:"acceptance_status" validate:"omitempty,oneof=created awaiting_approval published rejected"`
	IsEdited  string `query:"is_edited" validate:"omitempty,oneof=true false"`
	types.MetaQuery
}

func (r *GetAdminListingsReq) SetDefault() {
	r.MetaQuery.SetDefault()
}

type GetAdminListingsResp struct {
	Items []AdminListingItem `json:"items"`
	Meta  types.Meta         `json:"meta"`
}

type AdminListingItem struct {
	Id           string  `json:"id" db:"id"`
	BusinessName string  `json:"business_name" db:"business_name"`
	Title        string  `json:"title" db:"title"`
	ImgURL       *string `json:"image_url" db:"image_url"`
	City         string  `json:"city" db:"city"`
	Province     string  `json:"province" db:"province"`
	AccStatus    string  `json:"acceptance_status" db:"acceptance_status"`
	CreatedAt    string  `json:"created_at" db:"created_at"`
	UpdatedAt    string  `json:"updated_at" db:"updated_at"`
}
