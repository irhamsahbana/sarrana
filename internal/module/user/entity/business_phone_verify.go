package entity

import (
	"codebase-app/internal/infrastructure/config"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
)

type SendPhoneVerificationCodeReq struct {
	Phone string `json:"phone" validate:"required"`
}

func (r *SendPhoneVerificationCodeReq) Validate() error {
	var IsValid bool
	var country string

	if config.Envs.Twilio.CountryConstaint == "CANADA" {
		IsValid = pkg.IsCanadianPhoneNumber(r.Phone)
		country = "Canadian"
	} else if config.Envs.Twilio.CountryConstaint == "INDONESIA" {
		IsValid = pkg.IsIndonesianPhoneNumber(r.Phone)
		country = "Indonesian"
	} else {
		return errmsg.NewHttpErrors(400).
			Add("phone", "country is not supported").
			Message("Country is not supported")
	}

	if !IsValid {
		return errmsg.NewHttpErrors(400).
			Add("phone", "phone number is not a valid "+country+" phone number").
			Message("Phone number is not a valid " + country + " phone number")
	}

	return nil
}

type VerifyPhoneReq struct {
	SendPhoneVerificationCodeReq
	UserId string `json:"-" validate:"ulid"`
	Code   string `json:"code" validate:"required"`
}
