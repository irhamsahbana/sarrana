package ports

import (
	"codebase-app/internal/module/payment/entity"
	"context"
)

type PaymentRepository interface {
	HandlePayment(ctx context.Context, req *entity.StripeWebhookData) error
}

type PaymentService interface {
	GetPaymentDetail(ctx context.Context, req *entity.GetPaymentDetailReq) (entity.GetPaymentDetailResp, error)
	StripeWebhook(ctx context.Context, body []byte, signHeader string) error
}
