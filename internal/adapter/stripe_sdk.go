package adapter

import (
	"codebase-app/internal/infrastructure/config"

	"github.com/stripe/stripe-go/v81"
)

func WithStripeSDK() Option {
	return func(a *Adapter) {
		stripe.Key = config.Envs.Stripe.SecretKey
	}
}
