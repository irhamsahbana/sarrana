package event

type EmailVerificationEventPayload struct {
	Email string `json:"email"`
	Token string `json:"token"`
	Mode  string `json:"mode"`
}
