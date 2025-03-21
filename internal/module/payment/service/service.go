package service

import (
	"codebase-app/internal/module/payment/entity"
	"codebase-app/internal/module/payment/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"encoding/json"
	"strconv"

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

func (s *paymentService) StripeWebhook(ctx context.Context, body []byte, signHeader string) error {
	eventStripe, err := s.stripeInt.Webhook(ctx, body, signHeader)
	if err != nil {
		log.Error().Err(err).Any("payload", string(body)).Msg("service::StripeWebhook - failed to verify webhook")
		return err
	}

	err = json.Unmarshal(body, &eventStripe)
	if err != nil {
		log.Error().Err(err).Msg("service::StripeWebhook - failed to unmarshal body")
		return err
	}

	switch eventStripe.Type {
	case "checkout.session.completed":
		var (
			session  stripe.CheckoutSession
			duration int
		)
		err := json.Unmarshal(eventStripe.Data.Raw, &session)
		if err != nil {
			log.Error().Err(err).Msg("service::StripeWebhook - failed to unmarshal session")
			return err
		}

		// logic when direct publish for listing using stripe
		if session.Metadata["listing_id"] != "" { // check if listing_id is not empty, it means it's a direct publish
			duration, err = strconv.Atoi(session.Metadata["duration"]) // convert duration to int
			if err != nil {
				log.Error().Err(err).Any("metadata", session.Metadata).Msg("service::StripeWebhook - failed to convert duration to int")
				return err
			}
		}

		data := &entity.StripeWebhookData{
			PaymentId: session.Metadata["payment_id"],
			ListingId: session.Metadata["listing_id"],
			Duration:  duration,
			Status:    string(session.Status),
			Email:     session.CustomerEmail,
		}

		// handle payment
		res, err := s.repo.HandlePayment(ctx, data)
		if err != nil {
			return err
		}

		// publish email
		err = s.repo.PublishPaymentEmail(ctx, &res.Ev)
		if err != nil {
			return err
		}

	case "checkout.session.expired":
		var session stripe.CheckoutSession
		err := json.Unmarshal(eventStripe.Data.Raw, &session)
		if err != nil {
			log.Error().Err(err).Msg("service::StripeWebhook - failed to unmarshal session")
			return err
		}

		data := &entity.StripeWebhookData{
			PaymentId: session.Metadata["payment_id"],
			Status:    string(session.Status),
			Email:     session.CustomerEmail,
		}

		// handle payment
		_, err = s.repo.HandlePayment(ctx, data)
		if err != nil {
			return err
		}
	}

	return nil
}
