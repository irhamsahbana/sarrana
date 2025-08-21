package event

type ForgotPasswordEventPayload struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	Token string `json:"token"`
}
