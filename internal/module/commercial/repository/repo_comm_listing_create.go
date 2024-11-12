package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) CreateCommercialListing(ctx context.Context, req *entity.CreateCommListingReq) error {
	query := `
		INSERT INTO commercial_listings (
			id,
			commercial_id,
			city_id,
			title,
			description,
			latitude,
			longitude,
			image_url,
			image_filename
		) VALUES (?, (SELECT id FROM commercials WHERE user_id = ?),
		 ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query),
		ulid.Make().String(),
		req.UserId,
		req.CityId,
		req.Title,
		req.Description,
		req.Latitude,
		req.Longitude,
		req.ImgURL,
		req.ImgFilename,
	)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateCommercialListing - Failed to insert")
		return err
	}

	return nil
}
