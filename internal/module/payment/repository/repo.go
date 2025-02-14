package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/payment/ports"
	"codebase-app/pkg/types/event"
	"context"
	"encoding/json"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
)

var _ ports.PaymentRepository = &paymentRepo{}

type paymentRepo struct {
	db             *sqlx.DB
	emailPublisher jetstream.Publisher
}

func NewPaymentRepository() *paymentRepo {
	return &paymentRepo{
		db:             adapter.Adapters.CrownersPostgres,
		emailPublisher: adapter.Adapters.EmailPublisher,
	}
}

func (r *paymentRepo) PublishPaymentEmail(ctx context.Context, req *event.EmailPaymentEventPayload) error {
	var pub = r.emailPublisher

	payloadBytes, err := json.Marshal(req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::paymentRepo-PublishPaymentEmail Error while marshalling payload")
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, event.SubjectEmailPayment, payloadBytes)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::paymentRepo-PublishPaymentEmail Error while publishing message")
		return err
	}

	return nil
}
