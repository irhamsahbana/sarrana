package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) GetCommercialPlans(ctx context.Context) ([]entity.CommercialPlan, error) {
	var result = make([]entity.CommercialPlan, 0)

	query := `
		SELECT
			id, name, price, credits, is_static
		FROM
			commercial_plans
		WHERE
			duration IS NULL
		ORDER BY id ASC
	`

	err := r.db.SelectContext(ctx, &result, query)
	if err != nil {
		log.Error().Err(err).Msg("repo::GetCommercialPlans - Failed to query")
		return nil, err
	}

	return result, nil
}

func (r *commercialRepo) GetCommercialPlansDuration(ctx context.Context) ([]entity.CommercialPlanDuration, error) {
	var result = make([]entity.CommercialPlanDuration, 0)

	query := `
		SELECT
			id, name, price, credits, duration
		FROM
			commercial_plans
		WHERE
			duration IS NOT NULL
		ORDER BY id ASC
	`

	err := r.db.SelectContext(ctx, &result, query)
	if err != nil {
		log.Error().Err(err).Msg("repo::GetCommercialPlansDuration - Failed to query")
		return nil, err
	}

	return result, nil
}
