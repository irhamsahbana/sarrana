package entity

import "codebase-app/pkg/types"

type GetListingInterestReq struct {
	UserId    string `validate:"required,ulid"`
	Role      string `validate:"required"`
	Page      int    `query:"page" validate:"required"`
	Paginate  int    `query:"paginate" validate:"required"`
	ListingId string `params:"id" validate:"ulid"`
}

func (r *GetListingInterestReq) SetDefault() {
	if r.Paginate < 1 {
		r.Paginate = 10
	}

	if r.Page < 1 {
		r.Page = 1
	}
}

type GetListingInterestResp struct {
	Items []ListingInterestItem `json:"items"`
	Meta  types.Meta            `json:"meta"`
}

type ListingInterestItem struct {
	UserId     string  `json:"user_id" db:"user_id"`
	Email      string  `json:"email" db:"email"`
	FName      string  `json:"first_name" db:"first_name"`
	LName      string  `json:"last_name" db:"last_name"`
	ProfPicURL *string `json:"profile_picture_url" db:"profile_picture_url"`
}
