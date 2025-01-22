package entity

type UpdateListingStatusReq struct {
	Id string `params:"id" validate:"ulid"`

	AccStatus string `json:"acceptance_status" validate:"required,oneof=published"`
}
