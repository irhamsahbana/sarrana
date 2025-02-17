package entity

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/pkg/errmsg"
)

type RegisterPersonalReq struct {
	Username    string  `json:"username" validate:"required,min=5,max=20,alphanum"`
	Fname       string  `json:"first_name" validate:"required"`
	Lname       string  `json:"last_name" validate:"required"`
	Email       string  `json:"email" validate:"required,email"`
	Pass        string  `json:"password" validate:"required,strong_password"`
	PassConfirm string  `json:"password_confirmation" validate:"required,eqfield=Pass"`
	Address     *string `json:"address" validate:"omitempty,min=5"`

	CityId string `json:"city_id" validate:"ulid,exist=cities.id"`
}

type RegisterCompanyReq struct {
	CompanyName     string  `json:"company_name" validate:"required,min=5"`
	Address         *string `json:"address" validate:"omitempty,min=5"`
	Email           string  `json:"email" validate:"required,email"`
	Pass            string  `json:"password" validate:"required,strong_password"`
	PassConfirm     string  `json:"password_confirmation" validate:"required,eqfield=Pass"`
	BusinessLicense string  `json:"business_license" validate:"base64"`

	CityId       string `json:"city_id" validate:"ulid,exist=cities.id"`
	ServiceId    string `json:"service_id" validate:"omitempty,ulid,exist=business_services.id"`
	ServiceOther string `json:"service_other"`

	// internal use only
	BLFilename string
	BLURL      string
}

func (r *RegisterCompanyReq) Validate() error {
	errs := errmsg.NewHttpErrors(400)
	if r.ServiceOther != "" && r.ServiceId != "" {
		errs.Add("service_other", "service_other and service_id cannot be filled at the same time")
	}

	if r.ServiceOther == "" && r.ServiceId == "" {
		errs.Add("service_id", "service_id or service_other is required")
	}

	if errs.HasErrors() {
		return errs
	}

	return nil
}

func (r *RegisterCompanyReq) RemoveBusinessLicense() {
	r.BusinessLicense = ""
}

type RegisterResult struct {
	domain.EmailVerificationToken
	Email string
}
