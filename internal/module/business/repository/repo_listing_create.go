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
	"github.com/shopspring/decimal"
)

func (r *businessRepo) lockBusiness(ctx context.Context, tx *sqlx.Tx, userId string) error {
	query := `SELECT 1 FROM businesses WHERE user_id = ? FOR UPDATE`
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), userId)
	return err
}

func (r *businessRepo) getCreditsLeft(ctx context.Context, tx *sqlx.Tx, userId string) (decimal.Decimal, error) {
	query := `SELECT credits FROM businesses WHERE user_id = ?`
	var creditsLeft decimal.Decimal
	err := tx.GetContext(ctx, &creditsLeft, r.db.Rebind(query), userId)
	if err != nil {
		log.Error().Err(err).Str("user_id", userId).Msg("repo::PublishListing - Failed to retrieve credits left")
	}
	return creditsLeft, err
}

func (r *businessRepo) getCreditsNeeded(ctx context.Context, tx *sqlx.Tx, duration int64) (decimal.Decimal, error) {
	query := `SELECT credits FROM business_plans WHERE duration = ?`
	var creditsNeeded decimal.Decimal
	err := tx.GetContext(ctx, &creditsNeeded, r.db.Rebind(query), duration)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Int64("duration", duration).Msg("repo::PublishListing - Duration not found")
			return decimal.Zero, errmsg.NewHttpErrors(404).Message("Duration not found")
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

func (r *businessRepo) logCreditUsage(ctx context.Context, tx *sqlx.Tx, listingId string, req *entity.CreateListingReq) error {
	var args = make([]any, 0, 3+len(req.Boosters))

	query := `
		WITH b AS (
			SELECT id FROM businesses WHERE user_id = ?
		)
	`
	args = append(args, req.UserId)

	query += `
		INSERT INTO business_credits_logs (
			business_id,
			credits,
			notes
		) VALUES
	`

	query += `
		((SELECT id FROM b), (SELECT credits * -1 FROM business_plans WHERE duration = ?), ?)
	`
	duration := strconv.Itoa(int(req.Duration))
	args = append(args, req.Duration, "publish listing with id "+listingId+" for "+duration+" day(s)")

	for _, booster := range req.Boosters {
		query += `
			,((SELECT id FROM b), (SELECT credits * -1 FROM business_boosters WHERE code = ?), ?)
		`
		args = append(args, booster, "publish listing with id "+listingId+" using booster "+booster)
	}

	_, err := tx.ExecContext(ctx, r.db.Rebind(query), args...)
	return err
}

func (r *businessRepo) updateCredits(ctx context.Context, tx *sqlx.Tx, userId string, creditsNeeded decimal.Decimal) error {
	query := `
		UPDATE businesses
		SET credits = credits - ?
		WHERE user_id = ?
	`
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), creditsNeeded, userId)
	return err
}

func (r *businessRepo) getBoosterCreditsNeeded(ctx context.Context, tx *sqlx.Tx, req *entity.CreateListingReq) (decimal.Decimal, error) {
	if len(req.Boosters) == 0 {
		return decimal.Zero, nil
	}

	type booster struct {
		Credits          decimal.Decimal `db:"credits"`
		NumberOfBoosters int64           `db:"number_of_boosters"`
	}

	var b booster

	query := `
		SELECT
			SUM(credits) AS credits,
			COUNT(*) AS number_of_boosters
		FROM
			business_boosters
		WHERE code IN (?)`
	query, args, err := sqlx.In(query, req.Boosters)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create IN query for boosters")
		return decimal.Zero, err
	}

	err = tx.GetContext(ctx, &b, tx.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Msg("Failed to query boosters")
		return decimal.Zero, err
	}

	if b.NumberOfBoosters != int64(len(req.Boosters)) {
		log.Warn().Any("booster", req.Boosters).Msg("Some boosters not found")
		return decimal.Zero, errmsg.NewHttpErrors(404).Add("boosters", "some boosters not found")
	}

	return b.Credits, err
}

func (r *businessRepo) RepublishListingWithCredits(ctx context.Context, req *entity.RepublishListingReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repo::RepublishListing - Failed to start transaction")
		return errmsg.NewHttpErrors(500).Message("Failed to start transaction")
	}
	defer func() {
		if err != nil {
			errRB := tx.Rollback()
			if errRB != nil {
				log.Error().Err(errRB).Msg("repo::RepublishListing - Failed to rollback transaction")
			}
			return
		}
		errCommit := tx.Commit()
		if errCommit != nil {
			log.Error().Err(errCommit).Msg("repo::RepublishListing - Failed to commit transaction")
		}
	}()

	if err := r.lockBusiness(ctx, tx, req.UserId); err != nil {
		log.Error().Err(err).Str("user_id", req.UserId).Msg("repo::RepublishListing - Failed to lock business")
		return errmsg.NewHttpErrors(500).Message("Failed to lock business")
	}

	creditsLeft, err := r.getCreditsLeft(ctx, tx, req.UserId)
	if err != nil {
		return err
	}

	creditsNeeded, err := r.getCreditsNeeded(ctx, tx, req.Duration)
	if err != nil {
		return err
	}

	reqCreate := &entity.CreateListingReq{
		UserId:   req.UserId,
		Boosters: req.Boosters,
	}

	boosterCreditsNeeded, err := r.getBoosterCreditsNeeded(ctx, tx, reqCreate)
	if err != nil {
		return err
	}

	totalCreditsNeeded := creditsNeeded.Add(boosterCreditsNeeded)

	if creditsLeft.LessThan(totalCreditsNeeded) {
		log.Warn().Any("payload", req).Msg("repo::RepublishListing - Insufficient credits")
		return errmsg.NewHttpErrors(400).Message("Insufficient credits")
	}

	err = r.updateCredits(ctx, tx, req.UserId, totalCreditsNeeded)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RepublishListing - Failed to update credits")
		return errmsg.NewHttpErrors(500).Message("Failed to update credits")
	}

	err = r.updateListingDuration(ctx, tx, req.Id, req.Duration)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RepublishListing - Failed to update listing duration")
		return errmsg.NewHttpErrors(500).Message("Failed to update listing duration")
	}

	err = r.logListingHistory(ctx, tx, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RepublishListing - Failed to log listing history")
		return errmsg.NewHttpErrors(500).Message("Failed to log listing history")
	}

	err = r.logCreditUsage(ctx, tx, req.Id, reqCreate)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RepublishListing - Failed to log credit usage")
		return errmsg.NewHttpErrors(500).Message("Failed to log credit usage")
	}

	return nil
}

func (r *businessRepo) updateListingDuration(ctx context.Context, tx *sqlx.Tx, listingId string, duration int64) error {
	query := `
		UPDATE
			business_listings
		SET
			acceptance_status = 'published',
			duration = ?,
			start_date = NOW(),
			end_date = NOW() + (INTERVAL '1 day' * ?),
			expiring_monitoring_at = NULL
		WHERE
			id = ?
		`
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), duration, duration, listingId)
	return err
}
