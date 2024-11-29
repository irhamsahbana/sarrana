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

func (r *commercialRepo) PublishCommercialListing(ctx context.Context, req *entity.PublishCommListingReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListing - Failed to begin transaction")
		return err
	}
	defer r.handleTransaction(tx, &err, req)

	err = r.checkListingUnpublished(ctx, tx, req)
	if err != nil {
		return err
	}

	err = r.lockCommercial(ctx, tx, req.UserId)
	if err != nil {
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
		return errmsg.NewHttpErrors(403).Message("Insufficient credits to continue publication")
	}

	err = r.updateListing(ctx, tx, req)
	if err != nil {
		return err
	}

	err = r.logListingHistory(ctx, tx, req)
	if err != nil {
		return err
	}

	err = r.logCreditUsage(ctx, tx, req)
	if err != nil {
		return err
	}

	err = r.updateCredits(ctx, tx, req)
	if err != nil {
		return err
	}

	return nil
}

func (r *commercialRepo) PublishCommercialListingDirectly(ctx context.Context, req *entity.PublishCommListingReq) (entity.DirectPublishResult, error) {
	var res entity.DirectPublishResult
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListingDirectly - Failed to begin transaction")
		return res, err
	}
	defer r.handleTransaction(tx, &err, req)

	if err = r.lockListing(ctx, tx, req.ListingId); err != nil {
		return res, err
	}

	if err = r.checkListingUnpublished(ctx, tx, req); err != nil {
		return res, err
	}

	type plan struct {
		Name  string  `db:"name"`
		Price float64 `db:"price"`
	}
	var (
		p           plan
		paymentId   = ulid.Make().String()
		listingName string
	)

	query := `SELECT title FROM commercial_listings WHERE id = ? AND commercial_id IN (SELECT id FROM commercials WHERE user_id = ?)`
	err = tx.GetContext(ctx, &listingName, r.db.Rebind(query), req.ListingId, req.UserId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repo::PublishCommercialListingDirectly - Listing not found")
			return res, errmsg.NewHttpErrors(404).Message("Listing not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListingDirectly - Failed to query listing name")
		return res, err
	}

	query = `SELECT name, price FROM commercial_plans WHERE duration = ?`
	err = tx.GetContext(ctx, &p, r.db.Rebind(query), req.Duration)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Int64("duration", req.Duration).Msg("repo::PublishCommercialListingDirectly - Duration not found")
			return res, errmsg.NewHttpErrors(404).Message("Duration not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListingDirectly - Failed to query plan name")
	}

	res.PaymentId = paymentId
	res.ListingId = req.ListingId
	res.Name = p.Name + " for " + listingName
	res.Price = p.Price
	res.Duration = int(req.Duration)

	query = `
		INSERT INTO commercial_payments (id, user_id, listing_id, amount)
		VALUES (?, ?, ?, ?) RETURNING (SELECT email FROM users WHERE id = ?)
	`

	err = tx.QueryRowxContext(ctx, r.db.Rebind(query), paymentId, req.UserId, req.ListingId, p.Price, req.UserId).Scan(&res.UserEmail)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListingDirectly - Failed to insert payment")
		return res, err
	}

	query = `
		INSERT INTO commercial_payment_items (
			id,
			payment_id,
			name,
			qty,
			per_item_amount,
			total_amount
		) VALUES (?, ?, ?, ?, ?, ?)
	`
	_, err = tx.ExecContext(ctx, r.db.Rebind(query), ulid.Make().String(), paymentId, p.Name, 1, p.Price, p.Price)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::PublishCommercialListingDirectly - Failed to insert payment item")
	}

	return res, nil
}

func (r *commercialRepo) lockListing(ctx context.Context, tx *sqlx.Tx, listingId string) error {
	query := `SELECT 1 FROM commercial_listings WHERE id = ? FOR UPDATE`
	_, err := tx.ExecContext(ctx, tx.Rebind(query), listingId)
	if err != nil {
		log.Error().Err(err).Str("listing_id", listingId).Msg("repo::PublishCommercialListingDirectly - Failed to lock listing")
	}
	return err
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
