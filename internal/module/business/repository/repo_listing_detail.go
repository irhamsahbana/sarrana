package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
)

func (r *businessRepo) GetListing(ctx context.Context, req *entity.GetListingReq) (entity.GetListingResp, error) {
	var (
		res  entity.GetListingResp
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
			l.id,
			l.title,
			l.description,
			ci.id AS city_id,
			ci.name AS city,
			st.id AS province_id,
			st.name AS province,
			l.latitude,
			l.longitude,
			l.image_url,
			l.acceptance_status,
			l.image_filename,
			l.duration,
			l.start_date,
			l.end_date,
			b.service_id,
			s.name AS service_name,
			s.is_accepted,
			CASE
				WHEN ur.name = 'admin' OR ur.name = 'superadmin' THEN b.name
				ELSE NULL
			END AS business_name,
			CASE
				WHEN ur.name = 'admin' OR ur.name = 'superadmin' THEN b.id
				ELSE NULL
			END AS business_id
		FROM
			business_listings l
		JOIN
			businesses b ON l.business_id = b.id
		JOIN
			user_role ur ON 1 = 1
		LEFT JOIN
			business_services s ON b.service_id = s.id
		JOIN
			cities ci ON l.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		WHERE
			l.id = ?
			AND l.deleted_at IS NULL
	`
	args = append(args, req.UserId, req.Id)

	if req.Role != "admin" && req.Role != "superadmin" {
		query += ` AND b.user_id = ?`
		args = append(args, req.UserId)
	}

	err := r.db.GetContext(ctx, &res, r.db.Rebind(query), args...)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repo::GetListing - Listing not found")
			return res, errmsg.NewHttpErrors(404).Message("Listing not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListing - Failed to query")
		return res, err
	}

	tags := make([]entity.Tag, 0)
	query = `
		SELECT
			t.id,
			t.title
		FROM
			business_listing_tags lt
		JOIN
			tags t ON lt.tag_id = t.id
		WHERE
			lt.listing_id = ?
	`
	err = r.db.SelectContext(ctx, &tags, r.db.Rebind(query), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListing - Failed to query tags")
		return res, err
	}
	res.Tags = tags

	return res, nil
}
