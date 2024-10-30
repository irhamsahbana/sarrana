package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
)

var _ ports.CommercialRepository = &commercialRepo{}

type commercialRepo struct {
	db             *sqlx.DB
	emailPublisher jetstream.Publisher
}

func NewCommercialRepository() *commercialRepo {
	return &commercialRepo{
		db:             adapter.Adapters.CrownersPostgres,
		emailPublisher: adapter.Adapters.EmailPublisher,
	}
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

func (r *commercialRepo) GetCommercialProfile(ctx context.Context, userId string) (entity.CommercialProfile, error) {
	var result entity.CommercialProfile

	query := `
		SELECT
			c.city_id,
			c.service_id,
			ci.state_id AS province_id,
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
			cs.is_accepted AS is_accepted,
			cs.name AS service
		FROM
			commercials c
		JOIN
			cities ci ON c.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		JOIN
			commercial_services cs ON c.service_id = cs.id
		WHERE
			c.user_id = ?
	`

	err := r.db.GetContext(ctx, &result, r.db.Rebind(query), userId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Msg("repo::GetCommercialProfile - No data found")
			return result, errmsg.NewHttpErrors(404).Message("Data not found")
		}
		log.Error().Err(err).Msg("repo::GetCommercialProfile - Failed to query")
		return result, err
	}

	return result, nil
}
