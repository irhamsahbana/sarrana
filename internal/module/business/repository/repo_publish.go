package repository

import (
	"codebase-app/pkg/types/event"
	"context"
	"encoding/json"
	"time"

	"github.com/rs/zerolog/log"
)

func (r *businessRepo) PublishEmailVerification(ctx context.Context, email, token string) error {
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

	_, err = pub.Publish(ctx, event.SubjectEmailVerification, payloadBytes)
	if err != nil {
		log.Error().Err(err).Any("payload", payload).Msg("repo::PublishEmailVerification - Error while publishing message")
		return err
	}

	return nil
}

func (r *businessRepo) PublishListingModeration(ctx context.Context, listingId string) error {
	var (
		pub     = r.listingPublisher
		payload = event.ListingModerationEventPayload{
			Id: listingId,
		}
	)

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Any("payload", payload).Msg("repo::PublishListingModeration - Error while marshalling payload")
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, event.SubjectListingModeration, payloadBytes)
	if err != nil {
		log.Error().Err(err).Any("payload", payload).Msg("repo::PublishListingModeration - Error while publishing message")
		return err
	}

	return nil
}
