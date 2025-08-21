package entity

import "github.com/shopspring/decimal"

type Plan struct {
	Id       string           `json:"id" db:"id"`
	Name     string           `json:"name" db:"name"`
	Price    decimal.Decimal  `json:"price" db:"price"`
	Credits  *decimal.Decimal `json:"credits" db:"credits"`
	IsStatic bool             `json:"is_static" db:"is_static"`
}

type PlanDuration struct {
	Id       string           `json:"id" db:"id"`
	Name     string           `json:"name" db:"name"`
	Price    float64          `json:"price" db:"price"`
	Credits  *decimal.Decimal `json:"credits" db:"credits"`
	Duration *decimal.Decimal `json:"duration" db:"duration"`
}

type BuyPlanReq struct {
	UserId string `validate:"ulid"`
	PlanId string `json:"plan_id" validate:"ulid,exist=commercial_plans.id"`
	Qty    int64  `json:"qty" validate:"required"`
}

type BuyPlanResp struct {
	Url string `json:"url"`
}

type BuyPlanResult struct {
	PaymentId string          `json:"payment_id"`
	UserEmail string          `json:"user_email"`
	PlanId    string          `db:"plan_id"`
	Name      string          `db:"name"`
	Price     decimal.Decimal `db:"price"`
	Tax       *BuyPlanTax     `json:"tax"`
}

type BuyPlanTax struct {
	Name  string          `json:"name"`
	Qty   int64           `json:"qty"`
	Total decimal.Decimal `json:"total"`
}

type StripeWebhookData struct {
	PaymentId string
	ListingId string
	Duration  int
	Status    string
	Email     string
}
