package domain

import "time"

type ExcelFile struct {
	Id            int64      `db:"id"`
	UserId        int64      `db:"user_id"`
	Name          string     `db:"name"`
	Status        string     `db:"status"`
	Statistic     string     `db:"statistic"`
	ExcelFilePath string     `db:"excel_file_path"`
	CreatedAt     time.Time  `db:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at"`
	DeletedAt     *time.Time `db:"deleted_at"`
}
