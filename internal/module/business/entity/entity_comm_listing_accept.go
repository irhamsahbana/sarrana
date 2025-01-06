package entity

type AcceptListingReq struct {
	Id               string  `params:"id" validate:"required,ulid"`
	AcceptanceStatus string  `json:"acceptance_status" validate:"required,oneof=accepted rejected"`
	RejectedReason   *string `json:"rejected_reason" validate:"required_if=AcceptanceStatus rejected"`
}
