package dto

import "time"

type LoginRequest struct {
	Email      string `json:"email" validate:"required,email"`
	Password   string `json:"password" validate:"required"`
	RememberMe bool   `json:"remember_me"`
}

type LoginResponse struct {
	AccessToken     string     `json:"access_token"`
	CompanyName     string     `json:"company_name"`
	Id              int64      `json:"id"`
	Ulid            string     `json:"ulid"`
	Email           string     `json:"email"`
	FirstName       string     `json:"first_name"`
	LastName        string     `json:"last_name"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
}

type UserDetailResponse struct {
	Id              int64      `json:"id"`
	Ulid            string     `json:"ulid"`
	Email           string     `json:"email"`
	FirstName       string     `json:"first_name"`
	LastName        string     `json:"last_name"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
}

type RegisterRequest struct {
	FirstName            string `json:"first_name" validate:"required"`
	LastName             string `json:"last_name" validate:"required"`
	CompanyName          string `json:"company_name" validate:"required"`
	Email                string `json:"email" validate:"required,email,email_blacklist"`
	Password             string `json:"password" validate:"required,min=8,max=18"`
	PasswordConfirmation string `json:"password_confirmation" validate:"required,eqfield=Password"`
	SubscribeNewsletter  bool   `json:"subscribe_newsletter"`

	IsCreatedOnRFQ bool
}

type EmailVerificationRequest struct {
	Token string `json:"token" validate:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type ValidateResetPasswordTokenRequest struct {
	Token string `json:"token" validate:"required"`
}

type ResetPasswordRequest struct {
	Token                string `json:"token" validate:"required"`
	Password             string `json:"password" validate:"required,min=8,max=18"`
	PasswordConfirmation string `json:"password_confirmation" validate:"required,eqfield=Password"`
}

type UpdatePasswordRequest struct {
	CurrentPassword         string `json:"current_password" validate:"required"`
	NewPassword             string `json:"new_password" validate:"required,min=8,max=18"`
	NewPasswordConfirmation string `json:"new_password_confirmation" validate:"required,eqfield=NewPassword"`
}

type UpdateProfileRequest struct {
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name" validate:"required"`
	Email     string `json:"email" validate:"required,email,email_blacklist"`
}
