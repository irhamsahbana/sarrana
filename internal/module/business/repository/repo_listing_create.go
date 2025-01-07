package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"strconv"

	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *businessRepo) CreateListingWithCredits(ctx context.Context, req *entity.CreateListingReq) error {
	var (
		listingId = ulid.Make().String()
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			if errRollback := tx.Rollback(); errRollback != nil {
				log.Error().Err(errRollback).Msg("repo::CreateListing - Failed to rollback transaction")
			}
			return
		}
		if errCommit := tx.Commit(); errCommit != nil {
			log.Error().Err(errCommit).Msg("repo::CreateListing - Failed to commit transaction")
		}
	}()

	query := `
		INSERT INTO business_listings (
			id,
			business_id,
			city_id,
			title,
			price,
			description,
			latitude,
			longitude,
			image_url,
			image_filename,
			acceptance_status
		) VALUES (?, (SELECT id FROM businesses WHERE user_id = ?),
		 ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	acceptanceStatus := "published"
	if req.IsSafeGuardError {
		acceptanceStatus = "awaiting_approval"
	}

	_, err = tx.ExecContext(ctx, tx.Rebind(query),
		listingId,
		req.UserId,
		req.CityId,
		req.Title,
		req.Price,
		req.Description,
		req.Latitude,
		req.Longitude,
		req.ImgURL,
		req.ImgFilename,
		acceptanceStatus,
	)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert")
		return err
	}

	for _, tagId := range req.Tags {
		query = `INSERT INTO business_listing_tags (listing_id, tag_id) VALUES (?, ?)`
		_, err = tx.ExecContext(ctx, tx.Rebind(query), listingId, tagId)
		if err != nil {
			req.RemoveImage()
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert tags")
		}
	}

	err = r.lockCommercial(ctx, tx, req.UserId)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to lock commercial")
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
		req.RemoveImage()
		log.Warn().Any("payload", req).Msg("repo::CreateListing - Insufficient credits")
		return errmsg.NewHttpErrors(403).Message("Insufficient credits to continue publication")
	}

	err = r.logListingHistory(ctx, tx, listingId)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to log listing history")
		return err
	}

	err = r.logCreditUsage(ctx, tx, listingId, req.Duration)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to log credit usage")
		return err
	}

	err = r.updateCredits(ctx, tx, req.UserId, req.Duration)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to update credits")
	}

	return nil
}

func (r *businessRepo) CreateListingDirectly(ctx context.Context, req *entity.CreateListingReq) (entity.DirectPublishResult, error) {
	var (
		res       entity.DirectPublishResult
		listingId = ulid.Make().String()
		paymentId = ulid.Make().String()
	)
	res.ListingId = listingId
	res.PaymentId = paymentId
	res.Duration = req.Duration

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to begin transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			if errRollback := tx.Rollback(); errRollback != nil {
				log.Error().Err(errRollback).Msg("repo::CreateListing - Failed to rollback transaction")
			}
			return
		}
		if errCommit := tx.Commit(); errCommit != nil {
			log.Error().Err(errCommit).Msg("repo::CreateListing - Failed to commit transaction")
		}
	}()

	query := `
		INSERT INTO business_listings (
			id,
			business_id,
			city_id,
			title,
			price,
			description,
			latitude,
			longitude,
			image_url,
			image_filename
		) VALUES (?, (SELECT id FROM businesses WHERE user_id = ?),
		 ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query),
		listingId,
		req.UserId,
		req.CityId,
		req.Title,
		req.Price,
		req.Description,
		req.Latitude,
		req.Longitude,
		req.ImgURL,
		req.ImgFilename,
	)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert")
		return res, err
	}

	for _, tagId := range req.Tags {
		query = `INSERT INTO business_listing_tags (listing_id, tag_id) VALUES (?, ?)`
		_, err = tx.ExecContext(ctx, tx.Rebind(query), listingId, tagId)
		if err != nil {
			req.RemoveImage()
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert tags")
		}
	}

	type plan struct {
		Name  string  `db:"name"`
		Price float64 `db:"price"`
	}
	var (
		p plan
	)

	query = `SELECT name, price FROM business_plans WHERE duration = ?`
	err = tx.GetContext(ctx, &p, r.db.Rebind(query), req.Duration)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Int64("duration", req.Duration).Msg("repo::CreateListing - Duration not found")
			return res, errmsg.NewHttpErrors(404).Message("Duration not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to query plan name")
	}
	res.Name = p.Name + " for " + req.Title
	res.Price = p.Price

	query = `
		INSERT INTO payments (id, user_id, listing_id, amount)
		VALUES (?, ?, ?, ?) RETURNING (SELECT email FROM users WHERE id = ?)
	`

	err = tx.QueryRowxContext(ctx, tx.Rebind(query), paymentId, req.UserId, listingId, p.Price, req.UserId).Scan(&res.UserEmail)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert payment")
		return res, err
	}

	query = `
		INSERT INTO payment_items (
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
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert payment item")
	}

	return res, nil
}

func (r *businessRepo) lockCommercial(ctx context.Context, tx *sqlx.Tx, userId string) error {
	query := `SELECT 1 FROM businesses WHERE user_id = ? FOR UPDATE`
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), userId)
	return err
}

func (r *businessRepo) getCreditsLeft(ctx context.Context, tx *sqlx.Tx, userId string) (int64, error) {
	query := `SELECT credits FROM businesses WHERE user_id = ?`
	var creditsLeft int64
	err := tx.GetContext(ctx, &creditsLeft, r.db.Rebind(query), userId)
	if err != nil {
		log.Error().Err(err).Str("user_id", userId).Msg("repo::PublishListing - Failed to retrieve credits left")
	}
	return creditsLeft, err
}

func (r *businessRepo) getCreditsNeeded(ctx context.Context, tx *sqlx.Tx, duration int64) (int64, error) {
	query := `SELECT credits FROM business_plans WHERE duration = ?`
	var creditsNeeded int64
	err := tx.GetContext(ctx, &creditsNeeded, r.db.Rebind(query), duration)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Int64("duration", duration).Msg("repo::PublishListing - Duration not found")
			return 0, errmsg.NewHttpErrors(404).Message("Duration not found")
		}
		log.Error().Err(err).Any("duration", duration).Msg("repo::PublishListing - Failed to retrieve credits needed")
	}
	return creditsNeeded, err
}

func (r *businessRepo) logListingHistory(ctx context.Context, tx *sqlx.Tx, listingId string) error {
	query := `INSERT INTO business_listing_histories (id, listing_id, status) VALUES (?, ?, ?)`
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), ulid.Make().String(), listingId, "user_published")
	return err
}

func (r *businessRepo) logCreditUsage(ctx context.Context, tx *sqlx.Tx, listingId string, duration int64) error {
	query := `
		INSERT INTO business_credits_logs (business_id, credits, notes)
		VALUES (
			(SELECT business_id FROM business_listings WHERE id = ?),
			(SELECT -1 * credits FROM business_plans WHERE duration = ?),
			?
		)
	`
	durationStr := strconv.Itoa(int(duration))
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), listingId, duration, "publish listing with id "+listingId+" for "+durationStr+" month(s)")
	return err
}

func (r *businessRepo) updateCredits(ctx context.Context, tx *sqlx.Tx, userId string, duration int64) error {
	query := `
		UPDATE businesses
		SET credits = credits - (SELECT credits FROM business_plans WHERE duration = ?)
		WHERE user_id = ?
	`
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), duration, userId)
	return err
}
