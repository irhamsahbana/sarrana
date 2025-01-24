package entity

import "github.com/shopspring/decimal"

type CalculateListingReq struct {
	UserId   string   `json:"user_id" validate:"required"`
	Duration int64    `json:"duration" validate:"required"`
	Boosters []string `json:"boosters"`
}

type CalculateListingResp struct {
	Items []ItemCalculation `json:"items"`

	TaxPerCentage *decimal.Decimal `json:"tax_percentage"`
	TotalPrice    *decimal.Decimal `json:"total_price"`
	TaxAmount     *decimal.Decimal `json:"tax_amount"`
	TotalPayment  *decimal.Decimal `json:"total_payment"`

	CreditBalance *decimal.Decimal `json:"credit_balance"`
	TotalCredits  *decimal.Decimal `json:"total_credits"`
	IsSufficient  *bool            `json:"is_sufficient"`
	Shortfall     *decimal.Decimal `json:"shortfall"`
}

type ItemCalculation struct {
	Name    string          `json:"name"`
	Price   decimal.Decimal `json:"price"`
	Credits decimal.Decimal `json:"credits"`
}
