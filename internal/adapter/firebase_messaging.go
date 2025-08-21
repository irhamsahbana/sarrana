package adapter

import (
	"context"

	"github.com/rs/zerolog/log"
)

func WithFirebaseMessaging() Option {
	return func(a *Adapter) {
		if a.FirebaseAdminSDK == nil {
			log.Fatal().Msg("Firebase SDK is not initialized")
		}

		client, err := a.FirebaseAdminSDK.Messaging(context.Background())
		if err != nil {
			log.Fatal().Err(err).Msg("Error initializing firebase messaging")
		}

		log.Info().Msg("Firebase Messaging connected")
		a.FirebaseMessaging = client
	}
}
