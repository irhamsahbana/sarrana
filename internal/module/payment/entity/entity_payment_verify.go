package entity

type GetPaymentDetailReq struct {
	SessionId string `query:"session_id" validate:"required"`
}

type GetPaymentDetailResp struct {
	Status string `json:"status"`
}
