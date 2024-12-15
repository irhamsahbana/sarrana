package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) GetCommercialListing(ctx context.Context, req *entity.GetCommercialListingReq) (entity.GetCommercialListingRes, error) {
	var (
		res  entity.GetCommercialListingRes
		args = make([]any, 0)
	)

	query := `
		WITH user_role AS (
			SELECT
				r.name
			FROM
				users u
			JOIN
				roles r ON u.role_id = r.id
			WHERE
				u.id = ?
		)
		SELECT
			cl.id,
			cl.title,
			cl.description,
			ci.id AS city_id,
			ci.name AS city,
			st.id AS province_id,
			st.name AS province,
			cl.latitude,
			cl.longitude,
			cl.is_published,
			cl.image_url,
			cl.acceptance_status,
			cl.image_filename,
			cl.duration,
			cl.start_date,
			cl.end_date,
			cm.service_id,
			cs.name AS service_name,
			cs.is_accepted,
			CASE
				WHEN ur.name = 'admin' OR ur.name = 'superadmin' THEN cm.name
				ELSE NULL
			END AS commercial_name,
			CASE
				WHEN ur.name = 'admin' OR ur.name = 'superadmin' THEN cm.id
				ELSE NULL
			END AS commercial_id
		FROM
			commercial_listings cl
		JOIN
			commercials cm ON cl.commercial_id = cm.id
		JOIN
			user_role ur ON 1 = 1
		JOIN
			commercial_services cs ON cm.service_id = cs.id
		JOIN
			cities ci ON cl.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		WHERE
			cl.id = ?
			AND cl.deleted_at IS NULL
	`
	args = append(args, req.UserId, req.Id)

	if req.Role != "admin" && req.Role != "superadmin" {
		query += ` AND cm.user_id = ?`
		args = append(args, req.UserId)
	}

	err := r.db.GetContext(ctx, &res, r.db.Rebind(query), args...)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repo::GetCommercialListing - Commercial listing not found")
			return res, errmsg.NewHttpErrors(404).Message("Commercial listing not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::GetCommercialListing - Failed to query")
		return res, err
	}

	return res, nil
}
