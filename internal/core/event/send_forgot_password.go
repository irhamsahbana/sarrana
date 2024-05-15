package event

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/domain"
	"context"
	"encoding/json"
	"time"

	"github.com/rs/zerolog/log"
)

type PasswordResetPayload struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

func PublishPasswordReset(user *domain.User, token *domain.PasswordResetToken) error {
	var (
		pub     = adapter.Adapters.EmailPublisher
		payload = PasswordResetPayload{
			Email: user.Email,
			Token: token.Token,
		}
	)

	payloadByte, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("events::SendPasswordReset - Error while marshalling payload")
		return err
	}

	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, SubjectPasswordReset, payloadByte)
	if err != nil {
		log.Error().Err(err).Msg("events::SendPasswordReset - Error while publishing password reset")
		return err
	}

	return nil
}
