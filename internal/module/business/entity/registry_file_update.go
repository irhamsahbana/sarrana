package entity

type UpdateRegistryFileReq struct {
	UserId string `validate:"ulid"`

	DocType string `json:"doc_type" validate:"required,oneof=license document image"`
	File    string `json:"file" validate:"base64"`

	// internal use only
	Filename string
	URL      string
	FileType string

	OldFilename *string
}

func (r *UpdateRegistryFileReq) RemoveFile() {
	r.File = ""
}
