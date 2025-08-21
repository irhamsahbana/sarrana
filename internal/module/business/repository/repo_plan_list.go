package repository

import (
	"codebase-app/internal/module/business/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *businessRepo) GetPlans(ctx context.Context) ([]entity.Plan, error) {
	var result = make([]entity.Plan, 0)

	query := `
		SELECT
			id, name, price, credits, is_static
		FROM
			business_plans
		WHERE
			duration IS NULL
		ORDER BY id ASC
	`

	err := r.db.SelectContext(ctx, &result, query)
	if err != nil {
		log.Error().Err(err).Msg("repo::GetPlans - Failed to query")
		return nil, err
	}

	return result, nil
}

func (r *businessRepo) GetPlansDuration(ctx context.Context) ([]entity.PlanDuration, error) {
	var result = make([]entity.PlanDuration, 0)

	query := `
		SELECT
			id, name, price, credits, duration
		FROM
			business_plans
		WHERE
			duration IS NOT NULL
		ORDER BY id ASC
	`

	err := r.db.SelectContext(ctx, &result, query)
	if err != nil {
		log.Error().Err(err).Msg("repo::GetPlansDuration - Failed to query")
		return nil, err
	}

	return result, nil
}
