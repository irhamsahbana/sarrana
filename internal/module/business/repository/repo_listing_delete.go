package repository

import (
	"codebase-app/internal/module/business/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *businessRepo) DeleteListing(ctx context.Context, req *entity.DeleteListingReq) error {
	query := `
		UPDATE business_listings
		SET deleted_at = NOW()
		FROM
			businesses
		WHERE
			business_listings.business_id = businesses.id
			AND businesses.user_id = ?
			AND business_listings.id = ?
			AND business_listings.deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.UserId, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeletListing - Failed to delete")
		return err
	}

	return nil
}
