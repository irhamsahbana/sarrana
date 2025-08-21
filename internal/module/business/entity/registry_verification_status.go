package entity

type VerificationStatus struct {
	IsVerified bool   `json:"is_verified"`
	Msg        string `json:"msg"`
}
