package stripe

import (
	"codebase-app/internal/infrastructure/config"
	"codebase-app/internal/integration/stripe/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/rs/zerolog/log"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/checkout/session"
	"github.com/stripe/stripe-go/v81/webhook"
)

var _ StripeIntegrationContract = &stripeIntegration{}

type StripeIntegrationContract interface {
	CreateCheckoutSession(ctx context.Context, customerEmail string, items []entity.Item, metadata map[string]string) (*stripe.CheckoutSession, error)
	CheckoutSessionsList(ctx context.Context, query entity.CheckoutSessionQuery) ([]*stripe.CheckoutSession, error)
	CheckoutSessionDetail(ctx context.Context, sessionID string) (*stripe.CheckoutSession, error)
	Webhook(ctx context.Context, body []byte, signHeader string) (*stripe.Event, error)
}

type stripeIntegration struct {
}

func NewStripeIntegration() *stripeIntegration {
	return &stripeIntegration{}
}

func (s *stripeIntegration) CreateCheckoutSession(ctx context.Context, customerEmail string, items []entity.Item, metadata map[string]string) (*stripe.CheckoutSession, error) {
	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		Mode:               stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL:         stripe.String(config.Envs.Stripe.SuccessURL),
		CancelURL:          stripe.String(config.Envs.Stripe.CancelURL),
		CustomerEmail:      stripe.String(customerEmail),
	}

	lineItems := []*stripe.CheckoutSessionLineItemParams{}
	for _, item := range items {
		lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
			Quantity: stripe.Int64(item.Qty),
			PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
				Currency:   stripe.String(string(stripe.CurrencyUSD)),
				UnitAmount: stripe.Int64(item.ProductPriceInCent),
				ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
					Name: stripe.String(item.Productname),
				},
			},
		})
	}

	params.LineItems = lineItems

	if metadata != nil {
		params.Metadata = metadata
	}

	checkoutSession, err := session.New(params)
	if err != nil {
		log.Error().Err(err).Msg("stripe::CreateCheckoutSession - failed to create checkout session")
		return nil, err
	}

	return checkoutSession, nil
}

func (s *stripeIntegration) CheckoutSessionsList(ctx context.Context, query entity.CheckoutSessionQuery) ([]*stripe.CheckoutSession, error) {
	if query.Limit < 1 {
		query.Limit = 10
	}

	if query.StartingAfter != "" && query.EndingBefore != "" {
		log.Error().Msg("stripe::CheckoutSessionsList - both starting_after and ending_before are not allowed")
		return nil, errmsg.NewHttpErrors(400).Message("both starting_after and ending_before are not allowed")
	}

	params := &stripe.CheckoutSessionListParams{}
	params.Limit = &query.Limit

	if query.StartingAfter != "" {
		params.StartingAfter = &query.StartingAfter
	}

	if query.EndingBefore != "" {
		params.EndingBefore = &query.EndingBefore
	}

	iter := session.List(params)
	checkoutSessions := []*stripe.CheckoutSession{}
	for iter.Next() {
		checkoutSessions = append(checkoutSessions, iter.CheckoutSession())
	}

	if iter.Err() != nil {
		log.Error().Err(iter.Err()).Msg("stripe::CheckoutSessionsList - failed to list checkout sessions")
		return nil, iter.Err()
	}

	return checkoutSessions, nil
}

func (s *stripeIntegration) CheckoutSessionDetail(ctx context.Context, sessionID string) (*stripe.CheckoutSession, error) {
	checkoutSession, err := session.Get(sessionID, nil)
	if err != nil {
		log.Error().Err(err).Msg("stripe::CheckoutSessionDetail - failed to get checkout session")
		return nil, err
	}

	return checkoutSession, nil
}

func (s *stripeIntegration) Webhook(ctx context.Context, body []byte, signHeader string) (*stripe.Event, error) {
	webhookSecret := config.Envs.Stripe.WebhookSecret
	event, err := webhook.ConstructEvent(body, signHeader, webhookSecret)
	if err != nil {
		log.Error().Err(err).Msg("stripe::Webhook - failed to construct event")
		return nil, err
	}

	return &event, nil
}
