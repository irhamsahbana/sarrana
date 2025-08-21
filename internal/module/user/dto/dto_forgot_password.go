package dto

type ValidateResetPasswordTokenRequest struct {
	Token string `json:"token" validate:"required"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	Pass        string `json:"password" validate:"required,strong_password"`
	PassConfirm string `json:"password_confirmation" validate:"required,eqfield=Pass"`
}

type UpdatePasswordRequest struct {
	UserId string `json:"user_id" validate:"required,ulid"`

	CurrentPass string `json:"current_password" validate:"required"`
	NewPass     string `json:"new_password" validate:"required,strong_password"`
	NewPassConf string `json:"new_password_confirmation" validate:"required,eqfield=NewPass"`
}
