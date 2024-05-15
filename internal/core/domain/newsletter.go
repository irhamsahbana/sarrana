package domain

import "time"

type Newsletter struct {
	Id          int64      `db:"id"`
	UserId      int64      `db:"user_id"`
	Subject     string     `db:"subject"`
	Body        string     `db:"body"`
	ImgFilename *string    `db:"img_filename"`
	ImgPath     *string    `db:"img_path"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at"`
}
