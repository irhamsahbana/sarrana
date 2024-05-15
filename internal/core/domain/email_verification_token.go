package domain

import "time"

type EmailVerificationToken struct {
	Id             int64     `db:"id"`
	UserId         int64     `db:"user_id"`
	Token          string    `db:"token"`
	ExpirationDate time.Time `db:"expiration_date"`
}
