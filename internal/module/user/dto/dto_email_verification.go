package dto

type EmailVerificationRequest struct {
	Token string `json:"token" validate:"required"`
}

type EmailVerificationResponse struct {
}

type ResendEmailVerificationRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}
