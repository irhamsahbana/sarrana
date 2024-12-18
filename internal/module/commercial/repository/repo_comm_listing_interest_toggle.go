package repository

import (
	"codebase-app/internal/infrastructure/config"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) ToggleListingInterest(ctx context.Context, req *entity.ToggleListingInterestReq) (string, error) {
	var op string
	var msg string

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ToggleListingInterest - Failed to begin transaction")
		return msg, err
	}
	defer func() {
		if err != nil {
			errRB := tx.Rollback()
			if errRB != nil {
				log.Error().Err(errRB).Any("payload", req).Msg("repo::ToggleListingInterest - Failed to rollback transaction")
			}
			return
		}
		errCommit := tx.Commit()
		if errCommit != nil {
			log.Error().Err(errCommit).Any("payload", req).Msg("repo::ToggleListingInterest - Failed to commit transaction")
		}
	}()

	queryListing := `
		SELECT EXISTS(
			SELECT 1 FROM commercial_listings
			WHERE
			id = $1
			AND deleted_at IS NULL
			AND is_published = TRUE
			AND is_edited = FALSE
			AND acceptance_status = 'accepted'
			AND end_date > NOW()
			AND deleted_at IS NULL
		)`

	var exists bool
	err = tx.GetContext(ctx, &exists, queryListing, req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ToggleListingInterest - Failed to check listing")
		return msg, err

	}

	if !exists {
		log.Warn().Any("payload", req).Msg("repo::ToggleListingInterest - Listing not found or not published")
		return msg, errmsg.NewHttpErrors(404).Message("Listing not found or not published")
	}

	query := `SELECT EXISTS(SELECT 1 FROM commercial_user_interests WHERE user_id = $1 AND listing_id = $2)`
	err = tx.GetContext(ctx, &exists, query, req.UserId, req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ToggleListingInterest - Failed to check existing interest")
		return msg, err
	}

	if exists {
		query = `DELETE FROM commercial_user_interests WHERE user_id = $1 AND listing_id = $2`
		_, err = tx.ExecContext(ctx, query, req.UserId, req.ListingId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::ToggleListingInterest - Failed to remove interest")
			return msg, err
		}

		op = "-"
		msg = "Interest has been removed"

	} else {
		query = `INSERT INTO commercial_user_interests (user_id, listing_id) VALUES ($1, $2)`
		_, err = tx.ExecContext(ctx, query, req.UserId, req.ListingId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::ToggleListingInterest - Failed to add interest")
			return msg, err
		}

		op = "+"
		msg = "Interest has been saved"

		query = `INSERT INTO notifications
			(id, notifier_user_id, notified_user_id, entity_id, entity_type, title, message, link)
			VALUES (?, ?,
			(
				SELECT c.user_id
				FROM commercial_listings cl
				JOIN commercials c ON c.id = cl.commercial_id
				WHERE cl.id = ?
			)
			, ?, ?, ?, ?, ?)
		`

		_, err = tx.ExecContext(ctx, tx.Rebind(query),
			ulid.Make().String(),
			req.UserId,
			req.ListingId,
			req.ListingId,
			"commercial_listings",
			"New interest",
			"is interested to your listing",
			"{{commercial_base_url}}"+config.Envs.FrontendURL.CommercialListingDetail+req.ListingId,
		)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::ToggleListingInterest - Failed to insert notification")
			return msg, err
		}
	}

	queryLock := `SELECT id FROM commercial_listings WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`
	_, err = tx.ExecContext(ctx, queryLock, req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ToggleListingInterest - Failed to lock listing")
	}

	query = `
		UPDATE commercial_listings
		SET interest_counter = interest_counter ` + op + ` 1
		WHERE id = $1
	`

	_, err = tx.ExecContext(ctx, query, req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ToggleListingInterest - Failed to update interest counter")
		return msg, err
	}

	return msg, nil
}
