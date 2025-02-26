package repository

import (
	"codebase-app/internal/module/business/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *businessRepo) GetServices(ctx context.Context, req *entity.GetServicesReq) ([]entity.Service, error) {
	var result = make([]entity.Service, 0)

	query := `
		SELECT
			id, name, is_accepted
		FROM
			business_services
		WHERE
			deleted_at IS NOT NULL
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
		log.Error().Err(err).Msg("repo::GetServices - Failed to query")
		return nil, err
	}

	return result, nil
}
