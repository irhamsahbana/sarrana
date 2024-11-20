package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"strconv"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) TogglePublishCommListing(ctx context.Context, req *entity.ToggleCommListingPublishmentReq) (entity.ToggleCommListingPublishmentRes, error) {
	var res entity.ToggleCommListingPublishmentRes
	var IsPublished bool
	query := `
		UPDATE commercial_listings
		SET is_published = NOT is_published
		FROM
			commercials
		WHERE
			commercial_listings.commercial_id = commercials.id
			AND commercials.user_id = ?
			AND commercial_listings.id = ?
		RETURNING commercial_listings.is_published
	`

	err := r.db.QueryRowxContext(ctx, r.db.Rebind(query), req.UserId, req.Id).Scan(&IsPublished)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::TogglePublishCommListing - Failed to query")
		return res, err
	}

	if IsPublished {
		res.Message = "Your listing has been published"
	} else {
		res.Message = "Your listing has been unpublished"
	}

	return res, nil
}

func (r *commercialRepo) PublishCommercialListing(ctx context.Context, req *entity.PublishCommListingReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback()
			if errRollback != nil {
				log.Error().Err(errRollback).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to rollback transaction")
			}
		} else {
			errCommit := tx.Commit()
			if errCommit != nil {
				log.Error().Err(errCommit).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to commit transaction")
			}
		}
	}()

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM commercial_listings
			WHERE id = ?
			AND commercial_id IN (
				SELECT id
				FROM commercials
				WHERE user_id = ?
			)
			AND is_published = FALSE
		)
	`

	var isUnpublished bool
	err = tx.GetContext(ctx, &isUnpublished, r.db.Rebind(query), req.ListingId, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to query")
		return err
	}

	if !isUnpublished {
		return errmsg.NewHttpErrors(403).Message("Listing is already published")
	}

	queryLock := `SELECT 1 FROM commercials WHERE user_id = ? FOR UPDATE`
	_, err = tx.ExecContext(ctx, r.db.Rebind(queryLock), req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to query")
		return err
	}

	var creditsLeft int64
	query = `
		SELECT
			credits
		FROM commercials
		WHERE user_id = ?
	`
	err = tx.GetContext(ctx, &creditsLeft, r.db.Rebind(query), req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to query")
		return err
	}

	var creditsNeeded int64
	query = `
		SELECT
			credits
		FROM commercial_plans
		WHERE duration = ?
	`
	err = tx.GetContext(ctx, &creditsNeeded, r.db.Rebind(query), req.Duration)
	if err != nil {
		if err == sql.ErrNoRows {
			return errmsg.NewHttpErrors(404).Message("Duration not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to query")
		return err
	}

	if creditsLeft < creditsNeeded {
		return errmsg.NewHttpErrors(403).Message("Insufficient credits")
	}

	query = `
		UPDATE commercial_listings
		SET
			is_published = TRUE,
			duration = ?,
			updated_at = NOW()
		WHERE
			id = ?
			AND commercial_id IN (
				SELECT id
				FROM commercials
				WHERE user_id = ?
			)
	`

	_, err = tx.ExecContext(ctx, r.db.Rebind(query), req.Duration, req.ListingId, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to query")
		return err
	}

	query = `
		INSERT INTO commercial_listing_histories
		(id, listing_id, status)
		VALUES (?, ?, ?)
	`

	_, err = tx.ExecContext(ctx, r.db.Rebind(query), ulid.Make().String(), req.ListingId, "user_published")
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to query")
		return err
	}

	query = `
		INSERT INTO commercial_credits_logs
		(commercial_id, credits, notes)
		VALUES (
			(
				SELECT commercial_id
				FROM commercial_listings
				WHERE id = ?
			),
			(
				SELECT
					-1 * (SELECT credits FROM commercial_plans WHERE duration = ?)
			),
			?
		)
	`
	durationstr := strconv.Itoa(int(req.Duration))
	_, err = tx.ExecContext(ctx, r.db.Rebind(query),
		req.ListingId,
		req.Duration,
		"publish listing with id "+req.ListingId+" for "+durationstr+" month(s)",
	)

	query = `
		UPDATE commercials
		SET
			credits = credits - (SELECT credits FROM commercial_plans WHERE duration = ?)
		WHERE
			user_id = ?
	`
	_, err = tx.ExecContext(ctx, r.db.Rebind(query), req.Duration, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to query")
		return err
	}

	return nil
}
