package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/fee"
	"context"
	"database/sql"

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

	// create service if not exist
	if req.ServiceOther != nil {
		serviceId := ulid.Make().String()
		req.ServiceId = &serviceId

		query := `INSERT INTO business_services (id, name) VALUES (?, ?)`
		_, err = tx.ExecContext(ctx, tx.Rebind(query), serviceId, *req.ServiceOther)
		if err != nil {
			req.RemoveImage()
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert service")
			return res, err
		}
	}

	// create the listing
	query := `
		INSERT INTO business_listings (
			id,
			business_id,
			service_id,
			city_id,
			title,
			price,
			payment_type,
			description,
			latitude,
			longitude,
			image_url,
			image_filename,
			hashtags,
			color_hexadecimal,
			embedding,
			duration
		) VALUES (?, (SELECT id FROM businesses WHERE user_id = ?),
			?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
		)
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query),
		listingId,
		req.UserId,
		req.ServiceId,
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
		req.ColorHex,
		req.EmbeddedData,
		req.Duration,
	)
	if err != nil {
		req.RemoveImage()
		req.EmbeddedData = nil
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert")
		return res, err
	}

	// create boosters
	if len(req.Boosters) > 0 {
		err := r.createBoosters(ctx, tx, listingId, req.Boosters)
		if err != nil {
			req.RemoveImage()
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert boosters")
			return res, err
		}
	}

	type plan struct {
		Name  string          `db:"name"`
		Price decimal.Decimal `db:"price"`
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
	paymentAmount = p.Price

	// create proforma invoice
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

	// get boosters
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

	// add plan to payment items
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

	//add boosters to payment items
	if len(res.Boosters) > 0 {
		for _, booster := range res.Boosters {
			query += `, (?, ?, ?, 1, ?, ?)`
			paymentItemsArgs = append(paymentItemsArgs,
				ulid.Make().String(),
				paymentId,
				booster.Name, booster.Price,
				booster.Price,
			)

			paymentAmount = paymentAmount.Add(booster.Price)
		}
	}

	// add tax to payment items
	query += `, (?, ?, ?, 1, ?, ?)`

	tax, err := r.getTaxPercentage(ctx, req.UserId)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to get tax percentage")
		return res, err
	}

	finalAmount, _ := fee.CalculatePrice(paymentAmount, tax, decimal.Zero, true)
	taxAmount := finalAmount.Sub(paymentAmount)
	res.TaxAmount = &entity.TaxAmount{
		Name:  "Tax " + tax.Mul(decimal.NewFromFloat(100)).String() + "%",
		Price: taxAmount.RoundCeil(2).Mul(decimal.NewFromFloat(100)).IntPart(),
	}

	paymentItemsArgs = append(paymentItemsArgs,
		ulid.Make().String(),
		paymentId,
		"Tax "+tax.Mul(decimal.NewFromFloat(100)).String()+"%",
		taxAmount.RoundCeil(2),
		taxAmount.RoundCeil(2),
	)

	_, err = tx.ExecContext(ctx, r.db.Rebind(query), paymentItemsArgs...)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert payment items")
		return res, err
	}

	// update payment amount
	query = `UPDATE payments SET amount = ? WHERE id = ?`
	_, err = tx.ExecContext(ctx, r.db.Rebind(query), finalAmount.RoundCeil(2), paymentId)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to update payment amount")
		return res, err
	}

	return res, nil
}

func (r *businessRepo) RepublishListingDirectly(ctx context.Context, req *entity.RepublishListingReq) (entity.DirectPublishResult, error) {
	var (
		res entity.DirectPublishResult
		p   entity.Plan
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RepublishListing - Failed to begin transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			if errRollback := tx.Rollback(); errRollback != nil {
				log.Error().Err(errRollback).Msg("repo::RepublishListing - Failed to rollback transaction")
			}
			return
		}
		if errCommit := tx.Commit(); errCommit != nil {
			log.Error().Err(errCommit).Msg("repo::RepublishListing - Failed to commit transaction")
		}
	}()

	query := `SELECT name, price FROM business_plans WHERE duration = ?`
	err = tx.GetContext(ctx, &p, r.db.Rebind(query), req.Duration)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repo::RepublishListing - Duration not found")
			return res, errmsg.NewHttpErrors(404).Message("Duration not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::RepublishListing - Failed to query plan name")
	}

	type listing struct {
		Id               string  `db:"id"`
		UserId           string  `db:"user_id"`
		Title            string  `db:"title"`
		Email            string  `db:"email"`
		ExpirationStatus *string `db:"expiration_status"` //between active, expired, and null
	}

	query = `
		SELECT
			id,
			(
				SELECT user_id
				FROM businesses
				WHERE id = (
					SELECT business_id
					FROM business_listings
					WHERE id = ? AND deleted_at IS NULL
				)
			) AS user_id,
			title,
			CASE
				WHEN end_date IS NULL THEN NULL
				WHEN end_date < NOW() THEN 'expired'
				ELSE 'active'
			END AS expiration_status,
			(
				SELECT email
				FROM users
				WHERE id = ?
			) AS email
		FROM business_listings
		WHERE id = ? AND deleted_at IS NULL
	`

	var l listing
	err = tx.GetContext(ctx, &l, tx.Rebind(query), req.Id, req.UserId, req.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repo::RepublishListing - Listing not found")
			return res, errmsg.NewHttpErrors(404).Message("Listing not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::RepublishListing - Failed to get listing")
		return res, err
	}

	if l.UserId != req.UserId {
		err = errmsg.NewHttpErrors(403).Message("User not authorized")
		log.Warn().Any("payload", req).Msg("repo::RepublishListing - User not authorized")
		return res, err
	}

	if l.ExpirationStatus != nil && *l.ExpirationStatus == "active" {
		err = errmsg.NewHttpErrors(400).Message("Listing still active")
		log.Warn().Any("payload", req).Msg("repo::RepublishListing - Listing still active")
		return res, err
	}

	// update listing color and expiring_monitoring_at
	query = `
		UPDATE business_listings
		SET
			color_hexadecimal = ?,
			expiring_monitoring_at = NULL
		WHERE
			id = ?`
	_, err = tx.ExecContext(ctx, tx.Rebind(query), req.ColorHex, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RepublishListing - Failed to update color")
		return res, err
	}

	deleteBoostersQuery := `DELETE FROM business_listing_boosters WHERE listing_id = ?`
	_, err = tx.ExecContext(ctx, tx.Rebind(deleteBoostersQuery), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RepublishListing - Failed to delete boosters")
		return res, err
	}

	var (
		paymentId     = ulid.Make().String()
		paymentAmount = p.Price
	)

	res.Name = p.Name + " for " + l.Title + " [republish]"
	res.Price = p.Price
	res.PaymentId = paymentId
	res.ListingId = req.Id
	res.UserEmail = l.Email
	res.Duration = req.Duration

	query = `
		INSERT INTO payments (id, user_id, listing_id, amount)
		VALUES (?, ?, ?, 0)
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query), paymentId, req.UserId, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RepublishListing - Failed to insert payment")
		return res, err
	}

	// get boosters
	if len(req.Boosters) > 0 {
		query = `SELECT name, price FROM business_boosters WHERE code IN (?)`
		query, args, err := sqlx.In(query, req.Boosters)
		if err != nil {
			log.Error().Err(err).Msg("Failed to create IN query for boosters")
			return res, err
		}

		err = tx.SelectContext(ctx, &res.Boosters, tx.Rebind(query), args...)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::RepublishListing - Failed to query boosters")
			return res, err
		}

	}

	// add plan to payment items
	paymentItemsArgs := make([]any, 0, 10+len(res.Boosters)*5)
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

	// add boosters to payment items
	if len(res.Boosters) > 0 {
		for _, booster := range res.Boosters {
			query += `, (?, ?, ?, 1, ?, ?)`
			paymentItemsArgs = append(paymentItemsArgs, ulid.Make().String(), paymentId, booster.Name, booster.Price, booster.Price)

			paymentAmount = paymentAmount.Add(booster.Price)
		}
	}

	// add tax to payment items
	query += `, (?, ?, ?, 1, ?, ?)`

	tax, err := r.getTaxPercentage(ctx, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RepublishListing - Failed to get tax percentage")
		return res, err
	}

	// finalAmount is the total amount including tax
	finalAmount, _ := fee.CalculatePrice(paymentAmount, tax, decimal.Zero, true)
	taxAmount := finalAmount.Sub(paymentAmount)
	res.TaxAmount = &entity.TaxAmount{
		Name:  "Tax " + tax.Mul(decimal.NewFromFloat(100)).String() + "%",
		Price: taxAmount.RoundCeil(2).Mul(decimal.NewFromFloat(100)).IntPart(),
	}

	paymentItemsArgs = append(
		paymentItemsArgs,
		ulid.Make().String(),
		paymentId,
		"Tax "+tax.Mul(decimal.NewFromFloat(100)).String()+"%",
		taxAmount.RoundCeil(2),
		taxAmount.RoundCeil(2),
	)

	_, err = tx.ExecContext(ctx, r.db.Rebind(query), paymentItemsArgs...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert payment items")
		return res, err
	}

	query = `UPDATE payments SET amount = ? WHERE id = ?`
	_, err = tx.ExecContext(ctx, r.db.Rebind(query), finalAmount.RoundCeil(2), paymentId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to update payment amount")
		return res, err
	}

	return res, nil

}
