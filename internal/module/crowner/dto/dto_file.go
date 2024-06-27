package dto

import "mime/multipart"

type UploadFileRequest struct {
	File *multipart.FileHeader `form:"file" validate:"required"`
}

type DeleteFileRequest struct {
	FileName string `json:"filename" validate:"required"`
}

type Meta struct {
	Page      int `db:"page" json:"page"`
	Paginate  int `db:"paginate" json:"paginate"`
	TotalData int `db:"total_data" json:"total_data"`
	TotalPage int `db:"total_page" json:"total_page"`
}

func (m *Meta) CountTotalPage() int {
	if m.Paginate == 0 {
		m.Paginate = 1
	}

	totalPage := m.TotalData / m.Paginate
	if int(m.TotalData)%m.Paginate != 0 {
		totalPage++
	}

	if totalPage == 0 {
		totalPage = 1
	}

	return totalPage
}
