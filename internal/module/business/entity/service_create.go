package entity

type CreateServiceReq struct {
	Name string `json:"name" validate:"required"`
}
