package entity

import "codebase-app/pkg/types"

type GetAdminRegistriesReq struct {
	types.MetaQuery
	Name      string `query:"name" validate:"omitempty,min=3"`
	SortBy    string `query:"sort_by" validate:"omitempty,oneof=created_at name"`
	SortType  string `query:"sort_type" validate:"omitempty,oneof=asc desc"`
	IsCompany string `query:"is_company" validate:"omitempty,oneof=true false"`
	AccStatus string `query:"acceptance_status" validate:"omitempty,oneof=in_review approved"`
}

func (r *GetAdminRegistriesReq) SetDefault() {
	r.MetaQuery.SetDefault()
	if r.SortBy == "" {
		r.SortBy = "created_at"
	}

	if r.SortType == "" {
		r.SortType = "desc"
	}
}

type GetAdminRegistriesResp struct {
	Items []AdminRegistryItem `json:"items"`
	Meta  types.Meta          `json:"meta"`
}

type AdminRegistryItem struct {
	Id        string `json:"id" db:"id"`
	Name      string `json:"name" db:"name"`
	City      string `json:"city" db:"city"`
	Province  string `json:"province" db:"province"`
	IsCompany bool   `json:"is_company" db:"is_company"`
	AccStatus string `json:"acceptance_status" db:"acceptance_status"`
	CreatedAt string `json:"created_at" db:"created_at"`
}
