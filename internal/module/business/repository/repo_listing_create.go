package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"strconv"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"
)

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
			payment_type,
			description,
			latitude,
			longitude,
			image_url,
			image_filename,
			hashtags
		) VALUES (?, (SELECT id FROM businesses WHERE user_id = ?),
		 ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query),
		listingId,
		req.UserId,
		req.CityId,
		req.Title,
		req.Price,
		req.PaymentType,
		req.Description,
		req.Latitude,
		req.Longitude,
		req.ImgURL,
		req.ImgFilename,
		pq.Array(req.Hashtags),
	)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert")
		return res, err
	}

	if len(req.Boosters) > 0 {
		err := r.createBoosters(ctx, tx, listingId, req.Boosters)
		if err != nil {
			req.RemoveImage()
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert boosters")
			return res, err
		}
	}

	type plan struct {
		Name  string  `db:"name"`
		Price float64 `db:"price"`
	}
	var (
		p             plan
		paymentAmount decimal.Decimal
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
	paymentAmount = decimal.NewFromFloat(p.Price)

	query = `
		INSERT INTO payments (id, user_id, listing_id, amount)
		VALUES (?, ?, ?, 0) RETURNING (SELECT email FROM users WHERE id = ?)
	`

	err = tx.QueryRowxContext(ctx, tx.Rebind(query), paymentId, req.UserId, listingId, req.UserId).Scan(&res.UserEmail)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert payment")
		return res, err
	}

	// query boostes
	if len(req.Boosters) > 0 {
		query = `SELECT name, price FROM business_boosters WHERE code IN (?)`
		query, args, err := sqlx.In(query, req.Boosters)
		if err != nil {
			log.Error().Err(err).Msg("Failed to create IN query for boosters")
			return res, err
		}

		err = tx.SelectContext(ctx, &res.Boosters, tx.Rebind(query), args...)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to query boosters")
			return res, err
		}
	}

	paymentItemsArgs := make([]any, 0, 5+len(res.Boosters)*5)
	query = `
		INSERT INTO payment_items (
			id,
			payment_id,
			name,
			qty,
			per_item_amount,
			total_amount
		) VALUES (?, ?, ?, 1, ?, ?)
	`
	paymentItemsArgs = append(paymentItemsArgs, ulid.Make().String(), paymentId, p.Name, p.Price, p.Price)

	if len(res.Boosters) > 0 {
		for _, booster := range res.Boosters {
			query += `, (?, ?, ?, 1, ?, ?)`
			paymentItemsArgs = append(paymentItemsArgs, ulid.Make().String(), paymentId, booster.Name, booster.Price, booster.Price)

			paymentAmount = paymentAmount.Add(decimal.NewFromFloat(booster.Price))
		}
	}

	_, err = tx.ExecContext(ctx, r.db.Rebind(query), paymentItemsArgs...)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert payment items")
		return res, err
	}

	query = `UPDATE payments SET amount = ? WHERE id = ?`
	_, err = tx.ExecContext(ctx, r.db.Rebind(query), paymentAmount.StringFixed(4), paymentId)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to update payment amount")
		return res, err
	}

	return res, nil
}

func (r *businessRepo) lockBusiness(ctx context.Context, tx *sqlx.Tx, userId string) error {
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

func (r *businessRepo) updateCredits(ctx context.Context, tx *sqlx.Tx, userId string, creditsNeeded int64) error {
	query := `
		UPDATE businesses
		SET credits = credits - ?
		WHERE user_id = ?
	`
	_, err := tx.ExecContext(ctx, r.db.Rebind(query), creditsNeeded, userId)
	return err
}

func (r *businessRepo) getBoosterCreditsNeeded(ctx context.Context, tx *sqlx.Tx, req *entity.CreateListingReq) (int64, error) {
	if len(req.Boosters) == 0 {
		return 0, nil
	}

	type booster struct {
		Credits          int64 `db:"credits"`
		NumberOfBoosters int64 `db:"number_of_boosters"`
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
		return 0, err
	}

	err = tx.GetContext(ctx, &b, tx.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Msg("Failed to query boosters")
		return 0, err
	}

	if b.NumberOfBoosters != int64(len(req.Boosters)) {
		log.Warn().Any("booster", req.Boosters).Msg("Some boosters not found")
		return 0, errmsg.NewHttpErrors(404).Add("boosters", "some boosters not found")
	}

	return b.Credits, err
}
