package adapter

import (
	"codebase-app/internal/infrastructure/config"
	"context"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/typesense/typesense-go/v2/typesense"
)

func WithTypesense() Option {
	return func(a *Adapter) {
		client := typesense.NewClient(
			typesense.WithServer(config.Envs.Typesense.Server),
			typesense.WithAPIKey(config.Envs.Typesense.APIKey),
		)
		a.TypesenseClient = client

		// check connection
		if _, err := client.Health(context.Background(), 30*time.Second); err != nil {
			log.Fatal().Err(err).Msg("typesense connection error")
		}

		log.Info().Msg("Typesense connected")
	}
}
