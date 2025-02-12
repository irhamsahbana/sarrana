package domain

import (
	"codebase-app/pkg/types"
	"time"
)

type Role struct {
	Id   string `db:"id"`
	Name string `db:"name"`
}

type User struct {
	Id              string     `db:"id"`
	RoleId          string     `db:"role_id"`
	Fname           string     `db:"first_name"`
	Lname           string     `db:"last_name"`
	Email           string     `db:"email"`
	Pass            string     `db:"password"`
	Username        *string    `db:"username"`
	LastLogin       *time.Time `db:"last_login"`
	LastPassChange  *time.Time `db:"last_password_changes"`
	EmailVerifiedAt *time.Time `db:"email_verified_at"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
	DeletedAt       *time.Time `db:"deleted_at"`
}

type UserDetail struct {
	Id         string  `db:"id"`
	UserId     string  `db:"user_id"`
	BusinessId *string `db:"business_id"`
	CityId     *string `db:"city_id"`
	City       *string `db:"city"`
	Province   *string `db:"province"`

	FName *string `db:"first_name"`

	Phone           *string     `db:"phone_number"`
	Dob             *string     `db:"dob"`
	About           *string     `db:"about"`
	ProfilePicURL   *string     `db:"profile_picture_url"`
	ProfilePicName  *string     `db:"profile_picture_filename"`
	Subscribe       bool        `db:"subscribe_newsletter"`
	Coordinates     types.Point `db:"coordinates"`
	PhoneVerifiedAt *time.Time  `db:"phone_number_verified_at"`
}

type EmailVerificationToken struct {
	Id             string    `db:"id"`
	UserId         string    `db:"user_id"`
	Token          string    `db:"token"`
	ExpirationDate time.Time `db:"expiration_date"`
}

type PasswordResetToken struct {
	Id             string    `db:"id"`
	UserId         string    `db:"user_id"`
	Token          string    `db:"token"`
	ExpirationDate time.Time `db:"expiration_date"`
}

type RegisterResult struct {
	User   User
	Detail UserDetail
	Token  EmailVerificationToken
}

type ResendEmailVerificationResult struct {
	Email string
	Token string
	Mode  string
}

type ForgotPasswordResult struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	Token string `json:"token"`
	Mode  string `json:"mode"`
}

type MeResult struct {
	User    User
	Detail  UserDetail
	CityId  *string `db:"city_id"`
	StateId *string `db:"state_id"`
	City    *string `db:"city_name"`
	State   *string `db:"state_name"`
	Tags    []Tags  `db:"tags"`
}

type Tags struct {
	Id    string `db:"id"`
	Title string `db:"title"`
}

type LoginResult struct {
	User   User
	Detail UserDetail
	Role   Role
}

type UploadFileResult struct {
	Filename string `json:"filename"`
	Url      string `json:"url"`
}
