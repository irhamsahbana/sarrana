package dto

import (
	"time"
)

const (
	SubjectEmailVerification = "crowners.email.verification"
	SubjectForgotPassword    = "crowners.email.forgot_password"
)

type RegisterRequest struct {
	CityId      string `json:"city_id" validate:"required,ulid"`
	Fname       string `json:"first_name" validate:"required"`
	Lname       string `json:"last_name" validate:"required"`
	Email       string `json:"email" validate:"required,email"`
	Pass        string `json:"password" validate:"required,strong_password"`
	PassConfirm string `json:"password_confirmation" validate:"required,eqfield=Pass"`
	Dob         string `json:"dob" validate:"required,date"`
	Subscribe   bool   `json:"subscribe_newsletter"`
}

type RegisterResponse struct {
	Id        string `json:"id"`
	Fname     string `json:"first_name"`
	Lname     string `json:"last_name"`
	Email     string `json:"email"`
	Dob       string `json:"dob"`
	Subscribe bool   `json:"subscribe_newsletter"`
}

type LoginRequest struct {
	Email      string `json:"email" validate:"required,email"`
	Pass       string `json:"password" validate:"required"`
	RememberMe bool   `json:"remember_me"`
}

type LoginResponse struct {
	AccessToken     string     `json:"access_token"`
	Fname           string     `json:"first_name"`
	Lname           string     `json:"last_name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

type EmailVerificationRequest struct {
	Token string `json:"token" validate:"required"`
}

type EmailVerificationResponse struct {
}

type ResendEmailVerificationRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type MeRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`
	Role   string `json:"role" validate:"required,oneof=superadmin admin client"`
}

type MeResponse struct {
	Admin  MeResponseAdmin
	Client MeResponseClient
}

type MeResponseClient struct {
	Id              string     `json:"id"`
	Fname           string     `json:"first_name"`
	Lname           string     `json:"last_name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Subscribe       bool       `json:"subscribe_newsletter"`
	Dob             *string    `json:"dob"`
	Phone           *string    `json:"phone_number"`
	PhoneVerifiedAt *time.Time `json:"phone_number_verified_at"`
	City            string     `json:"city"`
	State           string     `json:"state"`
	About           *string    `json:"about"`
	CreatedAt       time.Time  `json:"created_at"`
}

type MeResponseAdmin struct {
	Id              string     `json:"id"`
	Fname           string     `json:"first_name"`
	Lname           string     `json:"last_name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

type ValidateResetPasswordTokenRequest struct {
	Token string `json:"token" validate:"required"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	Pass        string `json:"password" validate:"required,strong_password"`
	PassConfirm string `json:"password_confirmation" validate:"required,eqfield=Pass"`
}

type UpdatePasswordRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`

	CurrentPass string `json:"current_password" validate:"required"`
	NewPass     string `json:"new_password" validate:"required,strong_password"`
	NewPassConf string `json:"new_password_confirmation" validate:"required,eqfield=NewPass"`
}

type UpdateInterestRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`

	Interests []string `json:"interests" validate:"required,dive,ulid,is_exist=tags.id"`
}

type UpdateProfileRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`

	CityId    string  `json:"city_id" validate:"required,ulid"`
	Fname     string  `json:"first_name" validate:"required"`
	Lname     string  `json:"last_name" validate:"required"`
	Dob       string  `json:"dob" validate:"required,date"`
	Subscribe bool    `json:"subscribe_newsletter"`
	About     *string `json:"about"`
}

type UpdateEmailRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`
	Role   string `json:"role" validate:"required,oneof=superadmin admin client"`

	Email string `json:"email" validate:"required,email"`
}

type UpdatePhoneRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`
	Role   string `json:"role" validate:"required,oneof=superadmin admin client"`

	Phone string `json:"phone_number" validate:"required"`
}

// events
type EmailVerificationEventPayload struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

type ForgotPasswordEventPayload struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	Token string `json:"token"`
}
