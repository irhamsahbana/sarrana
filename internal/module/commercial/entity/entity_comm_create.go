package entity

type CreateCommServiceReq struct {
	Name string `json:"name" validate:"required"`
}
