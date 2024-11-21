package entity

type BuyCommercialPlanReq struct {
	UserId string `validate:"ulid"`
	PlanId string `json:"plan_id" validate:"ulid,exist=commercial_plans.id"`
	Qty    int64  `json:"qty" validate:"required"`
}

type BuyCommercialPlanRes struct {
	Url string `json:"url"`
}

type BuyCommercialPlanResult struct {
	PaymentId string  `json:"payment_id"`
	UserEmail string  `json:"user_email"`
	PlanId    string  `db:"plan_id"`
	Name      string  `db:"name"`
	Price     float64 `db:"price"`
}

type StripeWebhookData struct {
	PaymentId string
	ListingId string
	Duration  int
	Status    string
	Email     string
}
