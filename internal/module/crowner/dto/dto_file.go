package dto

import "mime/multipart"

type UploadFileRequest struct {
	File *multipart.FileHeader `form:"file" validate:"required"`
}

type DeleteFileRequest struct {
	FileName string `json:"filename" validate:"required"`
}
