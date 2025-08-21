package integration

import (
	"firebase.google.com/go/messaging"
	"github.com/rs/zerolog/log"
)

func (f *fcm) InvalidTokenLog(err error, userId, Token string) {
	if messaging.IsInvalidArgument(err) {
		log.Error().Err(err).Str("user_id", userId).Str("token", Token).Str("condition", "invalid_token").Msg("fcm::InvalidTokenLog failed to send notification")
	} else if messaging.IsRegistrationTokenNotRegistered(err) {
		log.Error().Err(err).Str("user_id", userId).Str("token", Token).Str("condition", "not_registered").Msg("fcm::InvalidTokenLog failed to send notification")
	} else {
		log.Error().Err(err).Str("user_id", userId).Str("token", Token).Msg("fcm::InvalidTokenLog failed to send notification")
	}
}
