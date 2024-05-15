package adapter

import (
	"codebase-app/internal/infrastructure"
	"context"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
)

func WithExcelProductConsumerNats(cctx jetstream.ConsumeContext) Option {
	return func(a *Adapter) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		nc, err := nats.Connect(infrastructure.Envs.EmailVerificationQueueNats.NatsURL)
		if err != nil {
			log.Fatal().Err(err).Msg("Error while connecting to nats server")
		}

		js, err := jetstream.New(nc)
		if err != nil {
			log.Fatal().Err(err).Msg("Error while connecting to nats jetstream")
		}

		// create a stream
		_, err = js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
			Name:        "excel-product-service",
			Description: "Excel product service stream",
			Subjects:    []string{"excel.>"},
			MaxBytes:    1024 * 1024 * 1024,
		})
		if err != nil {
			log.Fatal().Err(err).Msg("Error while creating nats jetstream stream")
		}

		stream, err := js.Stream(ctx, "excel-product-service")
		if err != nil {
			log.Fatal().Err(err).Msg("Error while getting nats jetstream stream")
		}

		consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
			Name:        "excel-product-service-consumer",
			Durable:     "excel-product-service-consumer",
			Description: "Excel product service consumer",
		})
		if err != nil {
			log.Fatal().Err(err).Msg("Error while creating nats jetstream consumer")
		}

		a.ExcelProductConsumerNats = consumer
		a.ExcelProductCtxNats = cctx
	}
}
