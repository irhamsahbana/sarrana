package adapter

import (
	"context"

	"github.com/rs/zerolog/log"
)

func WithCrownersFirebaseMessaging() Option {
	return func(a *Adapter) {
		if a.CrownersFirebaseAdminSDK == nil {
			log.Fatal().Msg("Crowners Firebase SDK is not initialized")
		}

		client, err := a.CrownersFirebaseAdminSDK.Messaging(context.Background())
		if err != nil {
			log.Fatal().Err(err).Msg("Error initializing firebase messaging")
		}

		log.Info().Msg("Crowners Firebase Messaging connected")
		a.CrownersFirebaseMessaging = client
	}
}
