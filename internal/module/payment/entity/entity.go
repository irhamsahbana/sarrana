package entity

type XxxReq struct {
}

type XxxRes struct {
}

type XxxResult struct {
}

type StripeWebhookData struct {
	PaymentId string
	ListingId string
	Duration  int
	Status    string
	Email     string
}
