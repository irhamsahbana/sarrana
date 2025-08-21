package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) GetCommercialServices(ctx context.Context, req *entity.GetCommercialServicesReq) ([]entity.CommercialService, error) {
	var result = make([]entity.CommercialService, 0)

	query := `
		SELECT
			*
		FROM
			commercial_services
		WHERE
		 	1 = 1
	`

	if req.IsAccepted {
		query += `
			AND is_accepted = TRUE
			ORDER BY name ASC
		`
	} else {
		query += `
			ORDER BY name ASC
		`
	}

	err := r.db.SelectContext(ctx, &result, query)
	if err != nil {
		log.Error().Err(err).Msg("repo::GetCommercialServices - Failed to query")
		return nil, err
	}

	return result, nil
}
