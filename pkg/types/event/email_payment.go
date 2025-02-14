package event

type EmailPaymentEventPayload struct {
	Email   string `json:"email"`
	Name    string `json:"name"`
	Invoice string `json:"invoice"`
}
