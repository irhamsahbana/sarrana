package event

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/domain"
	"context"
	"encoding/json"
	"time"

	"github.com/rs/zerolog/log"
)

type EmailVerificationPayload struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

func PublishEmailVerification(user *domain.User, token *domain.EmailVerificationToken) error {
	var (
		pub     = adapter.Adapters.EmailPublisher
		payload = EmailVerificationPayload{
			Email: user.Email,
			Token: token.Token,
		}
	)

	payloadByte, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("events::SendEmailVerification - Error while marshalling payload")
		return err
	}

	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err = pub.Publish(ctx, SubjectEmailVerification, payloadByte)
	if err != nil {
		log.Error().Err(err).Msg("events::SendEmailVerification - Error while publishing email verification")
		return err
	}

	return nil
}
