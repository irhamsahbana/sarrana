package cmd

import (
	integSafeGuard "codebase-app/internal/integration/openai-moderation"
	"sync"

	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/types/event"
	"context"
	"encoding/json"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func ListingModerationHandler(
	msg jetstream.Msg,
	db *sqlx.DB,
	safeGuard integSafeGuard.OpenAIModeration,
) {
	payload := &event.ListingModerationEventPayload{}

	err := json.Unmarshal(msg.Data(), payload)
	if err != nil {
		log.Error().Err(err).Msg("consumer::ListingModerationHandler Error while unmarshalling payload")
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Msg("consumer::ListingModerationHandler Error while rejecting message")
		}
		return
	}

	log.Info().Any("payload", payload.Log()).Msg("consumer::ListingModerationHandler Received message")

	// get listing for moderation
	tx, err := getListingForModeration(context.Background(), db, payload)
	if err != nil {
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::ListingModerationHandler Error while acknowledging message")
		}
		return
	}
	defer tx.Rollback()

	// Perform moderation actions here
	err = listingModeration(context.Background(), safeGuard, payload)
	if err != nil {
		// if listing is not safe or moderation system error, update acceptance status to awaiting_approval
		errUpdate := updateListingAcceptanceStatus(context.Background(), tx, payload, "awaiting_approval")
		if errUpdate != nil {
			if err := msg.Ack(); err != nil {
				log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::ListingModerationHandler Error while acknowledging message")
			}
			return
		}

		if err = tx.Commit(); err != nil {
			log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::ListingModerationHandler Error while committing transaction")
		}

		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::ListingModerationHandler Error while acknowledging message")
		}

		return
	}

	// if listing is safe, update acceptance status to published
	err = updateListingAcceptanceStatus(context.Background(), tx, payload, "published")
	if err != nil {
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::ListingModerationHandler Error while acknowledging message")
		}
		return
	}

	if err := msg.Ack(); err != nil {
		log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::ListingModerationHandler Error while acknowledging message")
	}

	if err = tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::ListingModerationHandler Error while committing transaction")
	}

	log.Info().Any("payload", payload.Log()).Msg("consumer::ListingModerationHandler Message processed successfully")
}

func getListingForModeration(
	ctx context.Context,
	db *sqlx.DB,
	payload *event.ListingModerationEventPayload,
) (*sqlx.Tx, error) {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::getListingForModeration Error while starting transaction")
		return nil, err
	}

	query := `
		SELECT
			l.id,
			l.title,
			l.description,
			l.image_url,
			array_to_string(l.hashtags, ',') AS hashtags,
			u.id AS owner_user_id
		FROM
			business_listings l
		JOIN
			businesses b ON l.business_id = b.id
		JOIN
			users u ON b.user_id = u.id
		WHERE
			l.id = ?
			AND l.deleted_at IS NULL
		FOR UPDATE
	`

	err = db.GetContext(ctx, payload, db.Rebind(query), payload.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::getListingForModeration Error while fetching listing")
		return tx, err
	}

	return tx, nil
}

func listingModeration(
	ctx context.Context,
	safeGuard integSafeGuard.OpenAIModeration,
	payload *event.ListingModerationEventPayload,
) error {
	// Perform moderation actions here
	var (
		wg               sync.WaitGroup
		errCustom        = errmsg.NewHttpErrors(400)
		isSafeGuardError bool
	)

	wg.Add(4)
	// check title
	go func() {
		defer wg.Done()
		isTitleSafe, errTitle := safeGuard.IsTextSafe(ctx, payload.Title)
		if errTitle != nil {
			isSafeGuardError = true
		}
		if !isTitleSafe {
			errCustom.Add("title", "title is not safe")
		}
	}()

	// check description
	go func() {
		defer wg.Done()
		isDescSafe, errDesc := safeGuard.IsTextSafe(ctx, payload.Description)
		if errDesc != nil {
			isSafeGuardError = true
		}
		if !isDescSafe {
			errCustom.Add("description", "description is not safe")
		}
	}()

	// check image
	go func() {
		defer wg.Done()
		isImageSafe, errImage := safeGuard.IsImageURLSafe(ctx, payload.ImgURL)
		if errImage != nil {
			isSafeGuardError = true
		}
		if !isImageSafe {
			errCustom.Add("image", "image is not safe")
		}
	}()

	// check hashtags
	go func() {
		defer wg.Done()
		isHashtagsSafe, errHashtags := safeGuard.IsTextSafe(ctx, payload.Hashtags)
		if errHashtags != nil {
			isSafeGuardError = true
		}
		if !isHashtagsSafe {
			errCustom.Add("hashtags", "hashtags is not safe")
		}
	}()

	wg.Wait()

	if errCustom.HasErrors() {
		log.Warn().Any("payload", payload.Log()).Any("errors", errCustom).Msg("consumer::listingModeration - Listing is not safe")
		return errCustom
	}

	if isSafeGuardError {
		log.Error().Any("payload", payload.Log()).Msg("consumer::listingModeration - Error while checking listing safety")
		return errmsg.NewHttpErrors(500).Message("Error while checking listing safety")
	}

	return nil
}

func updateListingAcceptanceStatus(
	ctx context.Context,
	tx *sqlx.Tx,
	payload *event.ListingModerationEventPayload,
	status string,
) error {
	if status == "awaiting_approval" || status == "" {
		query := `
		UPDATE
			business_listings
		SET
			acceptance_status = 'awaiting_approval'
		WHERE
			id = ?
		`

		_, err := tx.ExecContext(ctx, tx.Rebind(query), payload.Id)
		if err != nil {
			log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::updateListingAcceptanceStatus Error while updating listing acceptance status")
			return err
		}

		queryNotification := `
		INSERT INTO notifications (
			id,
			notified_user_id,
			entity_type,
			entity_id,
			title,
			message,
			link
		) VALUES (
		 	?, ?, ?, ?, ?, ?, ?
		)
		`

		_, err = tx.ExecContext(ctx, tx.Rebind(queryNotification),
			ulid.Make().String(),
			payload.OwnerUserId,
			"business_listings",
			payload.Id,
			"Listing is awaiting approval",
			"Your listing contain unsafe content, on manual check by our admin",
			"{{businesses_base_url}}/user/listing/"+payload.Id,
		)
		if err != nil {
			log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::updateListingAcceptanceStatus Error while inserting notification")
			return err
		}
	}

	if status == "published" {
		query := `
		UPDATE
			business_listings
		SET
			acceptance_status = 'published',
			start_date = NOW(),
			end_date = NOW() + INTERVAL '1 day' * duration
		WHERE
			id = ?
		`

		_, err := tx.ExecContext(ctx, tx.Rebind(query), payload.Id)
		if err != nil {
			log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::updateListingAcceptanceStatus Error while updating listing acceptance status")
			return err
		}
	}

	return nil
}
