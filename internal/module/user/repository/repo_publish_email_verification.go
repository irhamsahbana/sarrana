package repository

import (
	"codebase-app/internal/module/user/dto"
	"context"
	"encoding/json"
	"time"

	"github.com/rs/zerolog/log"
)

func (r *userRepo) PublishEmailVerification(ctx context.Context, payload *dto.EmailVerificationEventPayload) error {
	var (
		pub = r.emailPublisher
	)

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-PublishEmailVerification Error while marshalling payload")
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, dto.SubjectEmailVerification, payloadBytes)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-PublishEmailVerification Error while publishing message")
		return err
	}

	return nil
}
