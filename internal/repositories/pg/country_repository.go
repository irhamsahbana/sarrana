package pg

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/domain"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type CountryRepository struct {
	db *sqlx.DB
}

func NewCountryRepository() *CountryRepository {
	return &CountryRepository{db: adapter.Adapters.VenatronicsPostgres}
}

func (r *CountryRepository) FindAll(ctx context.Context) ([]*domain.Country, error) {
	var countries []*domain.Country
	err := r.db.SelectContext(ctx, &countries, "SELECT id, name, phonecode FROM countries")
	if err != nil {
		log.Error().Err(err).Msg("repository::CountryRepository-FindAll - Error while getting countries")
		return nil, err
	}
	return countries, nil
}
