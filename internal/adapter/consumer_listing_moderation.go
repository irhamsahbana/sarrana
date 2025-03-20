package adapter

import (
	"codebase-app/internal/infrastructure/config"
	"context"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
)

func WithListingModerationConsumerNats(cctx jetstream.ConsumeContext) Option {
	return func(a *Adapter) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		nc, err := nats.Connect(config.Envs.EmailVerificationQueueNats.NatsURL)
		if err != nil {
			log.Fatal().Err(err).Msg("Error while connecting to nats server")
		}

		js, err := jetstream.New(nc)
		if err != nil {
			log.Fatal().Err(err).Msg("Error while connecting to nats jetstream")
		}

		// create a stream
		_, err = js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
			Name:        "crowners-listing-moderation",
			Description: "Listing moderation stream for crowners app",
			Subjects:    []string{"crowners.listing.>"},
			MaxBytes:    1024 * 1024 * 1024,  // 1GB
			MaxAge:      time.Hour * 24 * 14, // 14 days
		})
		if err != nil {
			log.Fatal().Err(err).Msg("Error while creating nats jetstream stream")
		}

		stream, err := js.Stream(ctx, "crowners-listing-moderation")
		if err != nil {
			log.Fatal().Err(err).Msg("Error while getting nats jetstream stream")
		}

		consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
			Name:        "crowners-listing-moderation-consumer",
			Durable:     "crowners-listing-moderation-consumer",
			Description: "Listing moderation consumer for crowners app",
		})
		if err != nil {
			log.Fatal().Err(err).Msg("Error while creating nats jetstream consumer")
		}

		a.ListingModerationConsumerNats = consumer
		a.ListingModerationConsumerCtxNats = cctx

		log.Info().Msg("Listing moderation NATS consumer connected")
	}
}
