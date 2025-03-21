package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/payment/ports"
	"codebase-app/pkg/types/event"
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
)

var _ ports.PaymentRepository = &paymentRepo{}

type paymentRepo struct {
	db               *sqlx.DB
	emailPublisher   jetstream.Publisher
	listingPublisher jetstream.Publisher
}

func NewPaymentRepository() *paymentRepo {
	return &paymentRepo{
		db:               adapter.Adapters.CrownersPostgres,
		emailPublisher:   adapter.Adapters.EmailPublisher,
		listingPublisher: adapter.Adapters.ListingModerationPublisher,
	}
}

func (r *paymentRepo) PublishPaymentEmail(ctx context.Context, req *event.EmailPaymentEventPayload) error {
	var pub = r.emailPublisher

	var indexOfTax *int

	// check Descs in event.EmailPaymentEventPayload, and find "Tax x%" and its value
	for i, desc := range req.Descs {
		if strings.Contains(desc.Name, "Tax ") {
			tax := strings.Split(desc.Name, "Tax ")
			req.Tax.Percentage = tax[1]
			req.Tax.Amount = desc.TotalAmount
			indexOfTax = &i
		} else {
			req.AmountBeforeTax = req.AmountBeforeTax.Add(desc.TotalAmount)
		}
	}

	req.AmountBeforeTax = req.AmountBeforeTax.RoundCeil(2)

	// remove tax from Descs
	if indexOfTax != nil {
		req.Descs = append(req.Descs[:*indexOfTax], req.Descs[*indexOfTax+1:]...)
	}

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
