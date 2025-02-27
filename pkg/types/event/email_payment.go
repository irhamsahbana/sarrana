package event

import (
	"codebase-app/pkg"

	"github.com/shopspring/decimal"
)

type EmailPaymentEventPayload struct {
	Invoice string `json:"invoice"`
	Email   string `json:"email"`

	Name           string  `json:"name" db:"name"`
	BusinessNumber *string `json:"business_number" db:"business_number"`
	Phone          *string `json:"phone" db:"phone_number"`
	PaidAt         string  `json:"paid_at" db:"paid_at"`

	AmountBeforeTax decimal.Decimal `json:"amount_before_tax"`
	Amount          decimal.Decimal `json:"amount" db:"amount"`
	Descs           []Desc          `json:"descs"`

	Tax Tax `json:"tax"`

	PaidAtFormatted string
}

type Desc struct {
	Name          string          `json:"name" db:"name"`
	Qty           decimal.Decimal `json:"qty" db:"qty"`
	PerItemAmount decimal.Decimal `json:"per_item_amount" db:"per_item_amount"`
	TotalAmount   decimal.Decimal `json:"total_amount" db:"total_amount"`
}

type Tax struct {
	Percentage string          `json:"percentage"`
	Amount     decimal.Decimal `json:"amount"`
}

func (e *EmailPaymentEventPayload) Log() any {
	return map[string]any{
		"invoice": e.Invoice,
		"email":   pkg.CensorEmail(e.Email),
		"name":    e.Name,
		"amount":  e.Amount,
		"descs":   e.Descs,
	}
}
