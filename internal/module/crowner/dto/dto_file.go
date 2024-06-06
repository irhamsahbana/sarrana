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

	return totalPage
}

type PubEventInterestResponse struct {
	Data []struct {
		UserId string `json:"user_id"`
		Email  string `json:"email"`
		Fname  string `json:"first_name"`
		Lname  string `json:"last_name"`
	} `json:"data"`

	Meta Meta `json:"meta"`
}

type PubEventRsvpRequest struct {
	UserId string

	EventId string `params:"id" validate:"required,ulid,exist=crowners.id"`
}

type PubEventRsvpResponse struct {
	Data struct {
		UserId string `json:"user_id"`
		Email  string `json:"email"`
		Fname  string `json:"first_name"`
		Lname  string `json:"last_name"`
	} `json:"data"`

	Meta Meta `json:"meta"`
}
