package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) GetCommercial(ctx context.Context, req *entity.GetCommercialReq) (entity.GetCommercialRes, error) {
	var res entity.GetCommercialRes

	query := `
		SELECT
			c.name,
			c.address,
			ci.name AS city,
			st.name AS province,
			c.phone_number,
			c.business_license,
			c.image_url,
			c.latitude,
			c.longitude,
			c.about,
			cs.id AS service_id,
			cs.name AS service_name,
			cs.is_accepted,
			c.created_at
		FROM
			commercials c
		JOIN cities ci ON c.city_id = ci.id
		JOIN states st ON ci.state_id = st.id
		JOIN commercial_services cs ON c.service_id = cs.id
		WHERE
			c.deleted_at IS NULL
			AND c.id = ?
	`

	err := r.db.GetContext(ctx, &res, r.db.Rebind(query), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetCommercial - Failed to query")
		return res, err
	}

	return res, nil
}
