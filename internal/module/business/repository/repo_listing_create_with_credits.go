package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *businessRepo) IsCreditsSufficient(ctx context.Context, req *entity.CreateListingReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::IsCreditsSufficient - Failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			if errRollback := tx.Rollback(); errRollback != nil {
				log.Error().Err(errRollback).Msg("repo::IsCreditsSufficient - Failed to rollback transaction")
			}
			return
		}
		if errCommit := tx.Commit(); errCommit != nil {
			log.Error().Err(errCommit).Msg("repo::IsCreditsSufficient - Failed to commit transaction")
		}
	}()

	err = r.lockBusiness(ctx, tx, req.UserId)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::IsCreditsSufficient - Failed to lock commercial")
		return err
	}

	creditsLeft, err := r.getCreditsLeft(ctx, tx, req.UserId)
	if err != nil {
		return err
	}

	// get credits based on duration
	durationCreditsNeeded, err := r.getCreditsNeeded(ctx, tx, req.Duration)
	if err != nil {
		return err
	}

	// get credits based on booster codes
	boosterCreditsNeeded, err := r.getBoosterCreditsNeeded(ctx, tx, req)
	if err != nil {
		return err
	}

	creditsNeeded := durationCreditsNeeded.Add(boosterCreditsNeeded)

	if creditsLeft.LessThan(creditsNeeded) {
		req.RemoveImage()
		log.Warn().Any("payload", req).Msg("repo::IsCreditsSufficient - Insufficient credits")
		err = errmsg.NewHttpErrors(403).Message("Insufficient credits to continue publication")
		return err
	}

	return nil
}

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

	if req.ServiceOther != nil {
		serviceId := ulid.Make().String()
		req.ServiceId = &serviceId

		query := `INSERT INTO business_services (id, name) VALUES (?, ?)`
		_, err = tx.ExecContext(ctx, tx.Rebind(query), serviceId, *req.ServiceOther)
		if err != nil {
			req.RemoveImage()
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert service")
			return err
		}
	}

	query := `
		INSERT INTO business_listings (
			id,
			business_id,
			start_date,
			end_date,
			duration,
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
			acceptance_status,
			hashtags,
			color_hexadecimal,
			embedding
		) VALUES (
		 ?,
		 (SELECT id FROM businesses WHERE user_id = ?),
		 NOW(),
		 NOW() + INTERVAL '1 day' * ?,
	`

	query += `
		 ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
	)`

	acceptanceStatus := "published"
	if req.IsSafeGuardError {
		acceptanceStatus = "awaiting_approval"
	}

	_, err = tx.ExecContext(ctx, tx.Rebind(query),
		listingId,
		req.UserId,
		req.Duration,
		req.Duration,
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
		acceptanceStatus,
		pq.Array(req.Hashtags),
		req.ColorHex,
		req.EmbeddedData,
	)
	if err != nil {
		req.RemoveImage()
		req.EmbeddedData = nil
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert")
		return err
	}

	// insert boosters
	if len(req.Boosters) > 0 {
		err = r.createBoosters(ctx, tx, listingId, req.Boosters)
		if err != nil {
			req.RemoveImage()
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert boosters")
			return err
		}
	}

	err = r.lockBusiness(ctx, tx, req.UserId)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to lock commercial")
		return err
	}

	creditsLeft, err := r.getCreditsLeft(ctx, tx, req.UserId)
	if err != nil {
		return err
	}

	// get credits based on duration
	durationCreditsNeeded, err := r.getCreditsNeeded(ctx, tx, req.Duration)
	if err != nil {
		return err
	}

	// get credits based on booster codes
	boosterCreditsNeeded, err := r.getBoosterCreditsNeeded(ctx, tx, req)
	if err != nil {
		return err
	}

	creditsNeeded := durationCreditsNeeded.Add(boosterCreditsNeeded)

	if creditsLeft.LessThan(creditsNeeded) {
		req.RemoveImage()
		log.Warn().Any("payload", req).Msg("repo::CreateListing - Insufficient credits")
		err = errmsg.NewHttpErrors(403).Message("Insufficient credits to continue publication")
		return err
	}

	err = r.logListingHistory(ctx, tx, listingId)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to log listing history")
		return err
	}

	err = r.logCreditUsage(ctx, tx, listingId, req)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to log credit usage")
		return err
	}

	err = r.updateCredits(ctx, tx, req.UserId, creditsNeeded)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to update credits")
	}

	return nil
}

func (r *businessRepo) createBoosters(ctx context.Context, tx *sqlx.Tx, listingId string, boosters []string) error {
	query := `
		INSERT INTO business_listing_boosters (
			listing_id,
			booster_id
		)
			SELECT ?, id FROM business_boosters WHERE code IN (?)
	`

	query, args, err := sqlx.In(query, listingId, boosters)
	if err != nil {
		log.Error().Err(err).Msg("repo::CreateListing - Failed to insert boosters")
		return err
	}

	_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Msg("repo::CreateListing - Failed to insert boosters")
		return err
	}

	return nil
}
