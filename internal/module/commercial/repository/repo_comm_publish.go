package repository

import (
	"codebase-app/internal/module/user/dto"
	"context"
	"encoding/json"
	"time"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) PublishEmailVerification(ctx context.Context, email, token string) error {
	type d struct {
		Email string `json:"email"`
		Token string `json:"token"`
		Mode  string `json:"mode"`
	}
	var (
		pub     = r.emailPublisher
		payload = d{
			Email: email,
			Token: token,
			Mode:  "commercial",
		}
	)

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Any("payload", payload).Msg("repo::PublishEmailVerification - Error while marshalling payload")
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, dto.SubjectEmailVerification, payloadBytes)
	if err != nil {
		log.Error().Err(err).Any("payload", payload).Msg("repo::PublishEmailVerification - Error while publishing message")
		return err
	}

	return nil
}
