package dto

import (
	"mime/multipart"
	"time"
)

type RegisterRequest struct {
	CityId      *string `json:"city_id" validate:"required,ulid"`
	Fname       string  `json:"first_name" validate:"required"`
	Lname       string  `json:"last_name" validate:"required"`
	Email       string  `json:"email" validate:"required,email"`
	Pass        string  `json:"password" validate:"required,strong_password"`
	PassConfirm string  `json:"password_confirmation" validate:"required,eqfield=Pass"`
	Dob         string  `json:"dob" validate:"required,datetime=2006-01-02"`
	Subscribe   bool    `json:"subscribe_newsletter"`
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
	Email      string  `json:"email" validate:"required,email"`
	Pass       string  `json:"password" validate:"required"`
	FcmToken   *string `json:"token"`
	Role       string  `json:"role" validate:"required,oneof=admin user commercial business"`
	RememberMe bool    `json:"remember_me"`
}

func (r *LoginRequest) SetDefaults() {
	if r.Role == "" {
		r.Role = "user"
	}
}

type LoginResponse struct {
	AccessToken     string     `json:"access_token"`
	Id              string     `json:"id"`
	BusinessId      *string    `json:"business_id"`
	Fname           string     `json:"first_name"`
	Lname           string     `json:"last_name"`
	Email           string     `json:"email"`
	ProfilePicURL   *string    `json:"profile_picture_url"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Lat             float64    `json:"latitude"`
	Lng             float64    `json:"longitude"`
	City            string     `json:"city"`
	Province        string     `json:"province"`
	CreatedAt       time.Time  `json:"created_at"`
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
	CityId          *string    `json:"city_id"`
	ProvinceId      *string    `json:"province_id"`
	Fname           string     `json:"first_name"`
	Lname           string     `json:"last_name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Subscribe       bool       `json:"subscribe_newsletter"`
	Dob             *string    `json:"dob"`
	Phone           *string    `json:"phone_number"`
	PhoneVerifiedAt *time.Time `json:"phone_number_verified_at"`
	City            *string    `json:"city"`
	Province        *string    `json:"province"`
	About           *string    `json:"about"`
	ProfilePicURL   *string    `json:"profile_picture_url"`
	Lat             float64    `json:"latitude"`
	Lng             float64    `json:"longitude"`
	CreatedAt       time.Time  `json:"created_at"`
	Tags            []Tags     `json:"tags"`
}

type Tags struct {
	Id    string `json:"id"`
	Title string `json:"title"`
}

type MeResponseAdmin struct {
	Id              string     `json:"id"`
	Fname           string     `json:"first_name"`
	Lname           string     `json:"last_name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	ProfilePicURL   *string    `json:"profile_picture_url"`
	CreatedAt       time.Time  `json:"created_at"`
}

type UpdateInterestRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`

	Interests []string `json:"interests" validate:"required,min=3,dive,ulid,exist=tags.id"`
}

type UpdateProfileRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`

	CityId    *string `json:"city_id" validate:"required,ulid"`
	Fname     string  `json:"first_name" validate:"required"`
	Lname     string  `json:"last_name" validate:"required"`
	Dob       string  `json:"dob" validate:"required,datetime=2006-01-02"`
	Subscribe bool    `json:"subscribe_newsletter"`
	About     *string `json:"about"`
}

type UpdateEmailRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`
	Role   string `json:"role" validate:"required,oneof=superadmin admin client commercial business"`

	Email string `json:"email" validate:"required,email"`
}

type UpdatePhoneRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`
	Role   string `json:"role" validate:"required,oneof=superadmin admin client business"`

	Phone string `json:"phone_number" validate:"required,canadian_phone_number"`
}

type DeletePhoneRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`
	Role   string `json:"role" validate:"required,oneof=superadmin admin client business"`
}

type UpdateProfilePicRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`
	Role   string `json:"role" validate:"required,oneof=superadmin admin client"`

	ProfilePic *multipart.FileHeader `form:"profile_picture" validate:"required"`

	ProfilePicURL  *string `json:"profile_picture_url"`
	ProfilePicName *string `json:"profile_picture_filename"`
}

type UpdateProfilePicResponse struct {
	URL string `json:"url"`
}

// login social
type UserInfoGoogle struct {
	Id            string `json:"id"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Locale        string `json:"locale"`
	PicURL        string `json:"picture"`
	VerifiedEmail bool   `json:"verified_email"`
}

type LoginSocialRequest struct {
	Provider string  `json:"provider" validate:"required,oneof=google apple"`
	Email    string  `json:"email" validate:"required,email"`
	Fname    string  `json:"first_name" validate:"required"`
	Lname    string  `json:"last_name" validate:"required"`
	PicURL   *string `json:"picture_url"`
}

type LoginSocialResponse struct {
	AccessToken     string     `json:"access_token"`
	Fname           string     `json:"first_name"`
	Lname           string     `json:"last_name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

// storage
type UploadFileRequest struct {
	File *multipart.FileHeader `form:"file" validate:"required"`
}

type DeleteFileRequest struct {
	FileName string `json:"filename" validate:"required"`
}

// events
type EmailVerificationEventPayload struct {
	Email string `json:"email"`
	Token string `json:"token"`
	Mode  string `json:"mode"`
}

type ForgotPasswordEventPayload struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	Token string `json:"token"`
}
