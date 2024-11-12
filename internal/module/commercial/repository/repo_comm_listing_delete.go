package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) DeleteCommercialListing(ctx context.Context, req *entity.DeleteCommListingReq) error {
	query := `
		UPDATE commercial_listings
		SET deleted_at = NOW()
		FROM
			commercials
		WHERE
			commercial_listings.commercial_id = commercials.id
			AND commercials.user_id = ?
			AND commercial_listings.id = ?
			AND commercial_listings.deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.UserId, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeleteCommercialListing - Failed to delete")
		return err
	}

	return nil
}
