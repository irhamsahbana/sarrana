package service

import (
	"codebase-app/internal/module/payment/entity"
	"codebase-app/internal/module/payment/ports"
	"codebase-app/pkg/errmsg"
	"context"

	integration "codebase-app/internal/integration/stripe"

	"github.com/rs/zerolog/log"
	"github.com/stripe/stripe-go/v81"
)

var _ ports.PaymentService = &paymentService{}

type paymentService struct {
	repo      ports.PaymentRepository
	stripeInt integration.StripeIntegrationContract
}

func NewPaymentService(
	repo ports.PaymentRepository,
	si integration.StripeIntegrationContract,
) *paymentService {
	return &paymentService{
		repo:      repo,
		stripeInt: si,
	}
}

func (s *paymentService) GetPaymentDetail(ctx context.Context, req *entity.GetPaymentDetailReq) (entity.GetPaymentDetailResp, error) {
	var resp entity.GetPaymentDetailResp

	sess, err := s.stripeInt.CheckoutSessionDetail(ctx, req.SessionId)
	if err != nil {
		if stripeErr, ok := err.(*stripe.Error); ok {
			log.Error().Err(err).Msg("service::GetPaymentDetail - failed to get checkout session")
			return resp, errmsg.NewHttpErrors(stripeErr.HTTPStatusCode).Message(stripeErr.Msg)
		}

		return resp, err
	}

	resp.Status = string(sess.PaymentStatus)
	return resp, nil
}
