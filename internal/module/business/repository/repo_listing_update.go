package repository

import (
	"codebase-app/internal/module/business/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *businessRepo) UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error {
	var (
		args = make([]interface{}, 0)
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

	var acceptanceStatus string
	queryLock := `SELECT acceptance_status FROM business_listings WHERE id = ? FOR UPDATE`
	err = tx.GetContext(ctx, &acceptanceStatus, tx.Rebind(queryLock), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to lock row")
		return err
	}

	if acceptanceStatus == "published" {
		if req.IsSafeGuardError {
			acceptanceStatus = "awating_approval"
		} else {
			acceptanceStatus = "published"
		}
	} else if acceptanceStatus == "created" {
		acceptanceStatus = "created"
	} else {
		acceptanceStatus = "awaiting_approval"
	}

	query := `
		UPDATE business_listings
		SET
			title = ?,
			description = ?,
			city_id = ?,
			latitude = ?,
			longitude = ?,
	`
	args = append(args, req.Title, req.Desc, req.CityId, req.Lat, req.Lon)

	if req.Img != "" {
		query += `
			image_url = ?,
			image_filename = ?,
		`

		args = append(args, req.Img, req.ImgFilename)
	}

	query += `
			acceptance_status = ?,
			is_edited = TRUE,
			updated_at = NOW()
		WHERE
			id = ?
			AND deleted_at IS NULL
	`
	args = append(args, acceptanceStatus, req.Id)

	_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to update")
		return err
	}

	queryDelete := `
		DELETE FROM business_listing_tags
		WHERE
			listing_id = ?
	`
	_, err = tx.ExecContext(ctx, tx.Rebind(queryDelete), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to delete tags")
		return err
	}

	queryInsert := `
		INSERT INTO business_listing_tags (listing_id, tag_id)
		VALUES (?, ?)
	`
	for _, tag := range req.Tags {
		_, err = tx.ExecContext(ctx, tx.Rebind(queryInsert), req.Id, tag)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to insert tags")
			return err
		}
	}

	return nil
}
