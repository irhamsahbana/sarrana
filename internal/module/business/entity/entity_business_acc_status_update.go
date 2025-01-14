package entity

type UpdateRegistryAccStatusReq struct {
	Id        string `params:"id" validate:"ulid"`
	AccStatus string `json:"acceptance_status" validate:"required,oneof=approved rejected"`
}
