package entity

type Item struct {
	Qty                int64  `json:"qty"`
	Productname        string `json:"product_name"`
	ProductPriceInCent int64  `json:"product_price"`
}

type CheckoutSessionQuery struct {
	Limit         int64  `json:"limit"`
	StartingAfter string `json:"starting_after"`
	EndingBefore  string `json:"ending_before"`
}
