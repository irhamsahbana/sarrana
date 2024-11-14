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
			updated_at = NOW()
		WHERE
			id = ?
	`
	args = append(args, req.Id)

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), args...)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateCommercialListing - Failed to update")
		return err
	}

	return nil
}
