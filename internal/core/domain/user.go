package domain

import (
	"time"
)

type User struct {
	Id                  int64      `db:"id" json:"id"`
	RoleId              *int64     `db:"role_id" json:"role_id"`
	Ulid                string     `db:"ulid" json:"ulid"`
	FirstName           string     `db:"first_name" json:"first_name"`
	LastName            string     `db:"last_name" json:"last_name"`
	Email               string     `db:"email" json:"email"`
	Password            string     `db:"password" json:"password"`
	LastLogin           *time.Time `db:"last_login" json:"last_login"`
	LastPasswordChanges *time.Time `db:"last_password_changes" json:"last_password_changes"`
	RememberToken       *string    `db:"remember_token" json:"remember_token"`
	SubscribeNewsletter bool       `db:"subscribe_newsletter" json:"subscribe_newsletter"`
	EmailVerifiedAt     *time.Time `db:"email_verified_at" json:"email_verified_at"`
	IscreatedByAdmin    bool       `db:"is_created_by_admin" json:"is_created_by_admin"`
	IsCreatedOnRFQ      bool       `db:"is_created_on_rfq" json:"is_created_on_rfq"`
	CreatedAt           time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt           *time.Time `db:"deleted_at" json:"deleted_at"`
}
