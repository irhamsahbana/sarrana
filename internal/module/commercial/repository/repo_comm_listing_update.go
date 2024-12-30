package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error {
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

	var isPublished bool
	var acceptanceStatus string
	queryLock := `SELECT is_published FROM commercial_listings WHERE id = ? FOR UPDATE`
	err = tx.GetContext(ctx, &isPublished, tx.Rebind(queryLock), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to lock row")
		return err
	}

	if isPublished {
		if req.IsSafeGuardError {
			acceptanceStatus = "idle"
		} else {
			acceptanceStatus = "accepted"
		}
	} else {
		acceptanceStatus = "idle"
	}

	query := `
		UPDATE commercial_listings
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
			is_published = FALSE,
			is_edited = TRUE,
			updated_at = NOW()
		WHERE
			id = ?
	`
	args = append(args, acceptanceStatus, req.Id)

	_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to update")
		return err
	}

	return nil
}
