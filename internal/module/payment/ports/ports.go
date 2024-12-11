package ports

import (
	"codebase-app/internal/module/payment/entity"
	"context"
)

type PaymentRepository interface {
}

type PaymentService interface {
	GetPaymentDetail(ctx context.Context, req *entity.GetPaymentDetailReq) (entity.GetPaymentDetailResp, error)
}
