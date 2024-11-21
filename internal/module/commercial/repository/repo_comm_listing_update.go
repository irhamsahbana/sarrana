package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) UpdateCommercialListing(ctx context.Context, req *entity.UpdateCommListingReq) error {
	var (
		args = make([]interface{}, 0)
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateCommercialListing - Failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback()
			if errRollback != nil {
				log.Error().Err(errRollback).Any("payload", req).Msg("repo::UpdateCommercialListing - Failed to rollback transaction")
			}
		} else {
			errCommit := tx.Commit()
			if errCommit != nil {
				log.Error().Err(errCommit).Any("payload", req).Msg("repo::UpdateCommercialListing - Failed to commit transaction")
			}
		}
	}()

	queryLock := `SELECT 1 FROM commercial_listings WHERE id = ? FOR UPDATE`
	_, err = tx.ExecContext(ctx, tx.Rebind(queryLock), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateCommercialListing - Failed to lock commercial listing")
		return err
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
			acceptance_status = 'idle',
			is_published = FALSE,
			is_edited = TRUE,
			updated_at = NOW()
		WHERE
			id = ?
	`
	args = append(args, req.Id)

	_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateCommercialListing - Failed to update")
		return err
	}

	return nil
}
