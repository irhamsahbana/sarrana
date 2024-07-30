package adapter

import (
	"codebase-app/internal/infrastructure/config"
	"context"

	firebase "firebase.google.com/go"
	"github.com/rs/zerolog/log"

	"google.golang.org/api/option"
)

func WithCrownersFirebaseSDK() Option {
	return func(a *Adapter) {
		opt := option.WithCredentialsFile(config.Envs.DigihubFirebase.FilePath)
		app, err := firebase.NewApp(context.Background(), nil, opt)
		if err != nil {
			log.Fatal().Err(err).Msg("Error initializing firebase app")
		}

		log.Info().Msg("Crowners Firebase SDK connected")
		a.CrownersFirebaseAdminSDK = app
	}
}
