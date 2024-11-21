package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) TogglePublishCommListing(ctx context.Context, req *entity.ToggleCommListingPublishmentReq) (entity.ToggleCommListingPublishmentRes, error) {
	var res entity.ToggleCommListingPublishmentRes
	var IsPublished bool
	query := `
		UPDATE commercial_listings
		SET is_published = NOT is_published
		FROM
			commercials
		WHERE
			commercial_listings.commercial_id = commercials.id
			AND commercials.user_id = ?
			AND commercial_listings.id = ?
		RETURNING commercial_listings.is_published
	`

	err := r.db.QueryRowxContext(ctx, r.db.Rebind(query), req.UserId, req.Id).Scan(&IsPublished)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::TogglePublishCommListing - Failed to query")
		return res, err
	}

	if IsPublished {
		res.Message = "Your listing has been published"
	} else {
		res.Message = "Your listing has been unpublished"
	}

	return res, nil
}
