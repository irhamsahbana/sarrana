package stripe

import (
	"codebase-app/internal/infrastructure/config"
	"codebase-app/internal/integration/stripe/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/rs/zerolog/log"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/checkout/session"
	"github.com/stripe/stripe-go/v81/price"
)

var _ StripeIntegrationContract = &stripeIntegration{}

type StripeIntegrationContract interface {
	CreateCheckoutSession(ctx context.Context, items []entity.Item, metadata map[string]string) (*stripe.CheckoutSession, error)
	CheckoutSessionsList(ctx context.Context, query entity.CheckoutSessionQuery) ([]*stripe.CheckoutSession, error)
	CreatePrice(ctx context.Context, productName string, priceInCent int64) (*stripe.Price, error)
}

type stripeIntegration struct {
}

func NewStripeIntegration() *stripeIntegration {
	return &stripeIntegration{}
}

func (s *stripeIntegration) CreateCheckoutSession(ctx context.Context, items []entity.Item, metadata map[string]string) (*stripe.CheckoutSession, error) {
	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		Mode:               stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL:         stripe.String(config.Envs.Stripe.SuccessURL),
		CancelURL:          stripe.String(config.Envs.Stripe.CancelURL),
	}

	lineItems := []*stripe.CheckoutSessionLineItemParams{}
	for _, item := range items {
		lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
			Price:    stripe.String(item.PriceId),
			Quantity: stripe.Int64(item.Qty),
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

func (s *stripeIntegration) CreatePrice(ctx context.Context, productName string, priceInCent int64) (*stripe.Price, error) {
	params := &stripe.PriceParams{
		Currency:      stripe.String(string(stripe.CurrencyUSD)),
		BillingScheme: stripe.String(string(stripe.PriceBillingSchemePerUnit)),
		UnitAmount:    stripe.Int64(priceInCent),
		ProductData: &stripe.PriceProductDataParams{
			Name: stripe.String(productName),
		},
	}

	price, err := price.New(params)
	if err != nil {
		log.Error().Err(err).Msg("stripe::CreatePrice - failed to create price")
		return nil, err
	}

	return price, nil
}
