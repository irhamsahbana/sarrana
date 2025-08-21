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
			b.city_id,
			b.service_id,
			ci.state_id AS province_id,
			b.business_number,
			b.name,
			u.username,
			u.first_name,
			u.last_name,
			b.address,
			ci.name AS city,
			st.name AS province,
			b.phone_number,
			b.phone_number_verified_at,
			b.license_url,
			b.document_url,
			b.image_url,
			b.image_filename,
			b.latitude,
			b.longitude,
			b.about,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN TRUE
				ELSE FALSE
			END AS is_company,
			cs.name AS service_name,
			cs.is_accepted AS is_service_accepted,
			u.email,
			u.email_verified_at
		FROM
			businesses b
		JOIN
			cities ci ON b.city_id = ci.id
		JOIN
			users u ON u.id = b.user_id
		JOIN
			states st ON ci.state_id = st.id
		LEFT JOIN
			business_services cs ON b.service_id = cs.id
		WHERE
			b.user_id = ?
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
