package entity

import "codebase-app/pkg/errmsg"

type RepublishListingReq struct {
	UserId string `validate:"ulid"`

	Id       string   `json:"id" validate:"ulid"`
	IsDirect bool     `json:"is_direct"`
	Duration int64    `json:"duration" validate:"required"`
	Boosters []string `json:"boosters" validate:"omitempty,unique_in_slice,dive,oneof=color uplifter premium"`
	ColorHex *string  `json:"color_hexadecimal" validate:"omitempty,hexcolor,oneof=#258ad8 #d87925 #e9e1d3"`

	IsHasColorBooster bool
}

func (r *RepublishListingReq) Validate() error {
	for _, booster := range r.Boosters {
		if booster == "color" || booster == "premium" {
			r.IsHasColorBooster = true
			break
		}
	}

	if !r.IsHasColorBooster && r.ColorHex != nil {
		return errmsg.NewHttpErrors(400).Add("color_hexadecimal", "color_hexadecimal is not allowed without color booster or premium booster")
	}

	if r.IsHasColorBooster && r.ColorHex == nil {
		return errmsg.NewHttpErrors(400).Add("color_hexadecimal", "color_hexadecimal is required when color booster or premium booster is selected")
	}

	return nil
}
