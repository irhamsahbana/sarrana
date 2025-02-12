package entity

import (
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
)

type UpdateProfileReq struct {
	UserId string

	CityId       string  `json:"city_id" validate:"ulid,exist=cities.id"`
	ServiceId    *string `json:"service_id" validate:"omitempty,ulid,exist=business_services.id"`
	ServiceOther *string `json:"service_other" validate:"omitempty,min=3,max=255"`

	Name     string  `json:"name" validate:"required,min=3"`
	FName    *string `json:"first_name" validate:"omitempty,min=3"`
	LName    *string `json:"last_name" validate:"omitempty,min=3"`
	Username *string `json:"username" validate:"omitempty,min=3"`
	Address  string  `json:"address" validate:"required,min=3"`
	Phone    string  `json:"phone_number" validate:"required,min=10"`
	Lat      float64 `json:"latitude" validate:"latitude"`
	Lng      float64 `json:"longitude" validate:"longitude"`
	About    string  `json:"about" validate:"required,min=3"`
}

func (r *UpdateProfileReq) Validate() error {
	err := errmsg.NewHttpErrors(400)

	if r.ServiceId != nil && r.ServiceOther != nil {
		err.Add("service_id", "service id and service other cannot be used together")
		err.Add("service_other", "service id and service other cannot be used together")
	}

	if r.ServiceId == nil && r.ServiceOther == nil {
		err.Add("service_id", "service id or service other is required")
		err.Add("service_other", "service id or service other is required")
	}

	isCanadianNumber := pkg.IsCanadianPhoneNumber(r.Phone)
	if !isCanadianNumber {
		err.Add("phone_number", "phone number must be a valid Canadian phone number")
	}

	if err.HasErrors() {
		return err
	}

	return nil
}
