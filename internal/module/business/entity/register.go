package entity

import (
	"codebase-app/internal/module/user/domain"
	"encoding/json"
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
	BusinessNumber  string  `json:"business_number" validate:"required"`

	CityId string `json:"city_id" validate:"ulid,exist=cities.id"`

	// internal use only
	BLFilename string
	BLURL      string
}

func (r *RegisterCompanyReq) RemoveBusinessLicense() {
	r.BusinessLicense = ""
}

func (r *RegisterCompanyReq) Log() any {
	r.BusinessLicense = ""
	jsonb, _ := json.Marshal(r)
	return string(jsonb)
}

type RegisterResult struct {
	domain.EmailVerificationToken
	Email string
}
