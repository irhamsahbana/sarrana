package entity

import "github.com/shopspring/decimal"

type CalculateListingReq struct {
	UserId   string   `json:"user_id" validate:"required"`
	Method   string   `json:"method" validate:"required,oneof=credits direct"`
	Duration int64    `json:"duration" validate:"required"`
	Boosters []string `json:"boosters"`
}

type CalculateListingResp struct {
	Method string            `json:"method"`
	Items  []ItemCalculation `json:"items"`

	TaxPerCentage *decimal.Decimal `json:"tax_percentage"`
	TotalPrice    *decimal.Decimal `json:"total_price"`
	TotalPayment  *decimal.Decimal `json:"total_payment"`

	TotalCredits *decimal.Decimal `json:"credit_balance"`
	IsSufficient *bool            `json:"is_sufficient"`
	Shortfall    *decimal.Decimal `json:"shortfall"`
}

type ItemCalculation struct {
	Name string          `json:"name"`
	Cost decimal.Decimal `json:"cost"`
}
