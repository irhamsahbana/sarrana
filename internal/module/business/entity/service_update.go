package entity

type UpdateServiceReq struct {
	Id         string `validate:"ulid"`
	Name       string `json:"name" validate:"required"`
	IsAccepted bool   `json:"is_accepted"`
}
