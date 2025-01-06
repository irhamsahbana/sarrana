package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
)

func (r *businessRepo) GetProfile(ctx context.Context, userId string) (entity.Profile, error) {
	var result entity.Profile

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
			c.image_filename,
			c.latitude,
			c.longitude,
			c.about,
			cs.is_accepted AS is_accepted,
			cs.name AS service
		FROM
			businesses c
		JOIN
			cities ci ON c.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		JOIN
			business_services cs ON c.service_id = cs.id
		WHERE
			c.user_id = ?
	`

	err := r.db.GetContext(ctx, &result, r.db.Rebind(query), userId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", userId).Msg("repo::GetProfile - No data found")
			return result, errmsg.NewHttpErrors(404).Message("Data not found")
		}
		log.Error().Err(err).Any("payload", userId).Msg("repo::GetProfile - Failed to get profile")
		return result, err
	}

	return result, nil
}
