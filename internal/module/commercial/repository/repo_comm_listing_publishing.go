package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"strconv"

	"github.com/jmoiron/sqlx"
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
	defer r.handleTransaction(tx, &err, req)

	if err = r.checkListingUnpublished(ctx, tx, req); err != nil {
		return err
	}

	if err = r.lockCommercial(ctx, tx, req.UserId); err != nil {
		return err
	}

	creditsLeft, err := r.getCreditsLeft(ctx, tx, req.UserId)
	if err != nil {
		return err
	}

	creditsNeeded, err := r.getCreditsNeeded(ctx, tx, req.Duration)
	if err != nil {
		return err
	}

	if creditsLeft < creditsNeeded {
		log.Warn().Any("payload", req).Msg("repo::PublishCommercialListing - Insufficient credits")
		return errmsg.NewHttpErrors(403).Message("Insufficient credits")
	}

	if err = r.updateListing(ctx, tx, req); err != nil {
		return err
	}

	if err = r.logListingHistory(ctx, tx, req); err != nil {
		return err
	}

	if err = r.logCreditUsage(ctx, tx, req); err != nil {
		return err
	}

	if err = r.updateCredits(ctx, tx, req); err != nil {
		return err
	}

	return nil
}

func (r *commercialRepo) handleTransaction(tx *sqlx.Tx, err *error, req *entity.PublishCommListingReq) {
	if *err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			log.Error().Err(rollbackErr).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to rollback transaction")
		}
	} else {
		if commitErr := tx.Commit(); commitErr != nil {
			log.Error().Err(commitErr).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to commit transaction")
		}
	}
}

func (r *commercialRepo) checkListingUnpublished(ctx context.Context, tx *sqlx.Tx, req *entity.PublishCommListingReq) error {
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
	err := tx.GetContext(ctx, &isUnpublished, r.db.Rebind(query), req.ListingId, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to query listing unpublished status")
		return err
	}

	if !isUnpublished {
		log.Warn().Any("payload", req).Msg("repo::PublishCommercialListing - Listing is already published")
		return errmsg.NewHttpErrors(403).Message("Listing is already published")
	}

	return nil
}

func (r *commercialRepo) lockCommercial(ctx context.Context, tx *sqlx.Tx, userId string) error {
	query := `SELECT 1 FROM commercials WHERE user_id = ? FOR UPDATE`
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), userId)
	if err != nil {
		log.Error().Err(err).Msg("repo::PublishCommercialListing - Failed to lock commercial")
	}
	return err
}

func (r *commercialRepo) getCreditsLeft(ctx context.Context, tx *sqlx.Tx, userId string) (int64, error) {
	query := `SELECT credits FROM commercials WHERE user_id = ?`
	var creditsLeft int64
	err := tx.GetContext(ctx, &creditsLeft, r.db.Rebind(query), userId)
	if err != nil {
		log.Error().Err(err).Str("user_id", userId).Msg("repo::PublishCommercialListing - Failed to retrieve credits left")
	}
	return creditsLeft, err
}

func (r *commercialRepo) getCreditsNeeded(ctx context.Context, tx *sqlx.Tx, duration int64) (int64, error) {
	query := `SELECT credits FROM commercial_plans WHERE duration = ?`
	var creditsNeeded int64
	err := tx.GetContext(ctx, &creditsNeeded, r.db.Rebind(query), duration)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Int64("duration", duration).Msg("repo::PublishCommercialListing - Duration not found")
			return 0, errmsg.NewHttpErrors(404).Message("Duration not found")
		}
		log.Error().Err(err).Any("duration", duration).Msg("repo::PublishCommercialListing - Failed to retrieve credits needed")
	}
	return creditsNeeded, err
}

func (r *commercialRepo) updateListing(ctx context.Context, tx *sqlx.Tx, req *entity.PublishCommListingReq) error {
	query := `
		UPDATE commercial_listings
		SET is_published = TRUE, duration = ?, updated_at = NOW()
		WHERE id = ? AND commercial_id IN (
			SELECT id FROM commercials WHERE user_id = ?
		)
	`
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), req.Duration, req.ListingId, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to update listing")
	}
	return err
}

func (r *commercialRepo) logListingHistory(ctx context.Context, tx *sqlx.Tx, req *entity.PublishCommListingReq) error {
	query := `INSERT INTO commercial_listing_histories (id, listing_id, status) VALUES (?, ?, ?)`
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), ulid.Make().String(), req.ListingId, "user_published")
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to log listing history")
	}
	return err
}

func (r *commercialRepo) logCreditUsage(ctx context.Context, tx *sqlx.Tx, req *entity.PublishCommListingReq) error {
	query := `
		INSERT INTO commercial_credits_logs (commercial_id, credits, notes)
		VALUES (
			(SELECT commercial_id FROM commercial_listings WHERE id = ?),
			(SELECT -1 * credits FROM commercial_plans WHERE duration = ?),
			?
		)
	`
	durationStr := strconv.Itoa(int(req.Duration))
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), req.ListingId, req.Duration, "publish listing with id "+req.ListingId+" for "+durationStr+" month(s)")
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to log credit usage")
	}
	return err
}

func (r *commercialRepo) updateCredits(ctx context.Context, tx *sqlx.Tx, req *entity.PublishCommListingReq) error {
	query := `
		UPDATE commercials
		SET credits = credits - (SELECT credits FROM commercial_plans WHERE duration = ?)
		WHERE user_id = ?
	`
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), req.Duration, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to update credits")
	}
	return err
}
