package dto

import (
	"mime/multipart"
	"time"
)

type UpsertExcelFileRequest struct {
	File *multipart.FileHeader `json:"file" validate:"required"` // use for save to storage

	UserId      int64  `validate:"required"` // use for save to db
	Url         string // use for save to db
	Filename    string // use for save to db
	ExcelFileId int64  // use for publish to queue
}

type UpsertExcelFileResponse struct {
	URL string `json:"url"`
}

type ExcelFileListRequest struct {
	Page     int    `query:"page" validate:"required,min=1"`
	Paginate int    `query:"paginate" validate:"required,min=1,max=500"`
	SortBy   string `query:"sort_by" validate:"oneof=name status created_at"`
	SortType string `query:"sort_type" validate:"oneof=asc desc"`
	Status   string `query:"status" validate:"oneof=all processing completed failed"`
}

type ExcelFileListResponse struct {
	Id        int64     `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type ExcelFileDetailResponse struct {
	Id            int64     `json:"id"`
	Name          string    `json:"name"`
	Status        string    `json:"status"`
	ExcelFilePath string    `json:"excel_file_path"`
	CreatedAt     time.Time `json:"created_at"`
}
