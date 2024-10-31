package entity

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/pkg/errmsg"
)

type RegisterCommercialReq struct {
	Fname       string `json:"first_name" validate:"required"`
	Lname       string `json:"last_name" validate:"required"`
	Email       string `json:"email" validate:"required,email"`
	Pass        string `json:"password" validate:"required,strong_password"`
	PassConfirm string `json:"password_confirmation" validate:"required,eqfield=Pass"`

	CommercialName string `json:"commercial_name" validate:"required"`
	ServingCityId  string `json:"serving_city_id" validate:"ulid,exist=cities.id"`
	ServiceId      string `json:"service_id" validate:"omitempty,ulid,exist=commercial_services.id"`
	ServiceOther   string `json:"service_other"`
}

func (r *RegisterCommercialReq) Validate() error {
	errs := errmsg.NewHttpErrors(400)
	if r.ServiceOther != "" && r.ServiceId != "" {
		errs.Add("service_other", "service_other and service_id cannot be filled at the same time.")
	}

	if r.ServiceOther == "" && r.ServiceId == "" {
		errs.Add("service_id", "service_id or service_other is required.")
	}

	if errs.HasErrors() {
		return errs
	}

	return nil
}

type RegisterCommercialResult struct {
	domain.EmailVerificationToken
	Email string
}

type GetCommercialServicesReq struct {
	IsAccepted bool `json:"is_accepted"`
}

// {
//     "name": "{{$randomJobType}}",
//     "is_accepted": true
// }

type UpdateCommercialServiceReq struct {
	Id         string `validate:"ulid"`
	Name       string `json:"name" validate:"required"`
	IsAccepted bool   `json:"is_accepted"`
}

type CommercialService struct {
	Id         string `json:"id" db:"id"`
	Name       string `json:"name" db:"name"`
	IsAccepted bool   `json:"is_accepted" db:"is_accepted"`
}
