package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/lib/pq"
	"github.com/rs/zerolog/log"
)

func (r *businessRepo) UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error {
	var (
		args = make([]any, 0)
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback()
			if errRollback != nil {
				log.Error().Err(errRollback).Any("payload", req).Msg("repo::UpdateListing - Failed to rollback transaction")
			}
		} else {
			errCommit := tx.Commit()
			if errCommit != nil {
				log.Error().Err(errCommit).Any("payload", req).Msg("repo::UpdateListing - Failed to commit transaction")
			}
		}
	}()

	type status struct {
		AccStatus string  `db:"acceptance_status"`
		IsExpired *string `db:"is_expired"`
	}
	var stat status
	queryLock := `
		SELECT
			l.acceptance_status,
			CASE
				WHEN l.end_date IS NULL THEN NULL
				WHEN l.end_date < NOW() THEN 'expired'
				ELSE 'active'
			END AS is_expired
		FROM business_listings l
		WHERE id = ? FOR UPDATE`
	err = tx.GetContext(ctx, &stat, tx.Rebind(queryLock), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to lock row")
		return err
	}

	if stat.AccStatus == "awaiting_approval" || stat.AccStatus == "rejected" {
		log.Warn().Any("payload", req).Msg("repo::UpdateListing - Listing is not published yet or rejected")
		return errmsg.NewHttpErrors(403).Message("Listing is not published yet or rejected")
	}

	if req.IsSafeGuardError {
		query := `
				UPDATE business_listings
				SET
					title = ?,
					price = ?,
					payment_type = ?,
					hashtags = ?,
					description = ?,
					city_id = ?,
					latitude = ?,
					longitude = ?,
					is_edited = TRUE,

			`
		args = append(args, req.Title, req.Price, req.PaymentType, pq.Array(req.Hashtags),
			req.Desc, req.CityId, req.Lat, req.Lon)

		if stat.AccStatus == "published" && stat.IsExpired != nil && *stat.IsExpired == "active" {
			query += `
					acceptance_status = 'published',
				`
		} else if stat.AccStatus == "published" && stat.IsExpired != nil && *stat.IsExpired == "expired" {
			query += `
					acceptance_status = 'created',
					duration = NULL,
					start_date = NULL,
					end_date = NULL,
				`
		} else if stat.AccStatus == "created" {
			query += `
					acceptance_status = 'created',
			`
		}

		if req.Img != "" {
			query += `
					image_url = ?,
					image_filename = ?,
				`
			args = append(args, req.Img, req.ImgFilename)
		}

		query += `
					updated_at = NOW()
				WHERE
					id = ?
					AND deleted_at IS NULL
			`
		args = append(args, req.Id)
		_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to update")
			return err
		}
	} else {
		query := `
				UPDATE business_listings
				SET
					title = ?,
					price = ?,
					payment_type = ?,
					hashtags = ?,
					description = ?,
					city_id = ?,
					latitude = ?,
					longitude = ?,
					is_edited = TRUE,

			`
		args = append(args, req.Title, req.Price, req.PaymentType, pq.Array(req.Hashtags),
			req.Desc, req.CityId, req.Lat, req.Lon)

		if stat.AccStatus == "published" && stat.IsExpired != nil && *stat.IsExpired == "active" {
			query += `
					acceptance_status = 'awaiting_approval',
				`
		} else if stat.AccStatus == "published" && stat.IsExpired != nil && *stat.IsExpired == "expired" {
			query += `
					acceptance_status = 'created',
					duration = NULL,
					start_date = NULL,
					end_date = NULL,
				`
		} else if stat.AccStatus == "created" {
			query += `
					acceptance_status = 'created',
			`
		}

		if req.Img != "" {
			query += `
					image_url = ?,
					image_filename = ?,
				`
			args = append(args, req.Img, req.ImgFilename)
		}

		query += `
					updated_at = NOW()
				WHERE
					id = ?
					AND deleted_at IS NULL
			`
		args = append(args, req.Id)
		_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to update")
			return err
		}
	}

	return nil
}
