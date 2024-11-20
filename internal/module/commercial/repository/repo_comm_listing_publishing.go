package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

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
		UPDATE commercial_listings
		SET
			is_published = TRUE,
			updated_at = NOW()
		WHERE
			id = ?
			AND commercial_id IN (
				SELECT id
				FROM commercials
				WHERE user_id = ?
			)
			AND is_published = FALSE
	`

	_, err = tx.ExecContext(ctx, r.db.Rebind(query), req.ListingId, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to query")
		return err
	}

	return nil
}
