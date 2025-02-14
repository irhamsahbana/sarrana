package ports

import (
	"codebase-app/internal/module/payment/entity"
	"codebase-app/pkg/types/event"
	"context"
)

type PaymentRepository interface {
	HandlePayment(ctx context.Context, req *entity.StripeWebhookData) (entity.PaymentResult, error)

	PublishPaymentEmail(ctx context.Context, req *event.EmailPaymentEventPayload) error
}

type PaymentService interface {
	GetPaymentDetail(ctx context.Context, req *entity.GetPaymentDetailReq) (entity.GetPaymentDetailResp, error)
	StripeWebhook(ctx context.Context, body []byte, signHeader string) error
}
