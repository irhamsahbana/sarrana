package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

var _ ports.CommercialRepository = &commercialRepo{}

type commercialRepo struct {
	db *sqlx.DB
}

func NewCommercialRepository() *commercialRepo {
	return &commercialRepo{
		db: adapter.Adapters.CrownersPostgres,
	}
}

func (r *commercialRepo) RegisterCommercial(ctx context.Context, req *entity.RegisterCommercialReq) error {

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repo::RegisterCommercial - Failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Msg("repo::RegisterCommercial - Failed to rollback transaction")
			}
		} else {
			err = tx.Commit()
			if err != nil {
				log.Error().Err(err).Msg("repo::RegisterCommercial - Failed to commit transaction")
			}
		}
	}()

	query := ``

	_, err = tx.ExecContext(ctx, query, req)

	return nil
}

func (r *commercialRepo) GetCommercialServices(ctx context.Context) ([]entity.CommercialService, error) {
	var result = make([]entity.CommercialService, 0)

	query := `
		SELECT
			*
		FROM
			commercial_services
		WHERE
		 	is_accepted = TRUE
		ORDER BY
			name ASC
	`

	err := r.db.SelectContext(ctx, &result, query)
	if err != nil {
		log.Error().Err(err).Msg("repo::GetCommercialServices - Failed to query")
		return nil, err
	}

	return result, nil
}
