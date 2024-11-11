package entity

type Item struct {
	PriceId string `json:"price_id"`
	Qty     int64  `json:"qty"`
}

type CheckoutSessionQuery struct {
	Limit         int64  `json:"limit"`
	StartingAfter string `json:"starting_after"`
	EndingBefore  string `json:"ending_before"`
}
