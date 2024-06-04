package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/region/domain"
	"codebase-app/internal/module/region/dto"
	"codebase-app/internal/module/region/ports"
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type regionRepo struct {
	db *sqlx.DB
}

func NewRegionRepo() ports.RegionRepository {
	return &regionRepo{
		db: adapter.Adapters.CrownersPostgres,
	}
}

func (r *regionRepo) ListStates(ctx context.Context, req *dto.ListStatesRequest) ([]domain.State, error) {
	var (
		res = make([]domain.State, 0)
	)

	query := `
		SELECT
			id, name, latitude, longitude
		FROM
			states
		WHERE
			country_id = $1
		ORDER BY name ASC
	`

	err := r.db.SelectContext(ctx, &res, query, req.CountryId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repository::regionRepo-ListStates No state found")
			return res, nil
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::regionRepo-ListStates Error while fetching states")
		return nil, err
	}

	return res, nil
}

func (r *regionRepo) ListCities(ctx context.Context, req *dto.ListCitiesRequest) ([]domain.City, error) {
	var (
		res = make([]domain.City, 0)
	)

	query := `
		SELECT
			id, name, latitude, longitude
		FROM
			cities
		WHERE
			state_id = $1
		ORDER BY name ASC
	`

	err := r.db.SelectContext(ctx, &res, query, req.StateId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repository::regionRepo-ListCities No city found")
			return res, nil
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::regionRepo-ListCities Error while fetching cities")
		return nil, err
	}

	return res, nil
}

func (r *regionRepo) ListTimezones(ctx context.Context, req *dto.ListTimezonesRequest) ([]domain.Timezone, error) {
	var (
		res = make([]domain.Timezone, 0)
	)

	query := `
		SELECT
			id, tz_identifier, label, gmt_offset
		FROM
			timezones
		ORDER BY gmt_offset ASC
	`

	err := r.db.SelectContext(ctx, &res, query)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repository::regionRepo-ListTimezones No timezone found")
			return res, nil
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::regionRepo-ListTimezones Error while fetching timezones")
		return nil, err
	}

	return res, nil
}
