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
	res.Boosters = make([]string, 0)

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
			l.service_id,
			s.name AS service_name,
			l.title,
			l.description,
			CASE
				WHEN l.price = 0 THEN 'Ask for price'
				ELSE TO_CHAR(l.price, 'FM9999999999990.00')
			END AS price,
			REPLACE(l.payment_type, '_', ' ') as payment_type_formatted,
			l.payment_type,
			ci.id AS city_id,
			ci.name AS city,
			st.id AS province_id,
			st.name AS province,
			l.latitude,
			l.longitude,
			l.image_url,
			CASE
				WHEN end_date < NOW() THEN 'expired'
				ELSE l.acceptance_status
			END AS acceptance_status,
			l.image_filename,
			l.duration,
			l.start_date,
			l.end_date,
			l.hashtags,
			l.color_hexadecimal,
			b.address,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN b.name
				ELSE u.username
			END AS cmp_name,
			CASE
				WHEN ur.name = 'admin' OR ur.name = 'superadmin' THEN b.id
				ELSE NULL
			END AS business_id
		FROM
			business_listings l
		LEFT JOIN
			business_services s ON l.service_id = s.id
		JOIN
			businesses b ON l.business_id = b.id
		JOIN
			users u ON b.user_id = u.id
		JOIN
			user_role ur ON 1 = 1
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

	// get boosters
	query = `
		SELECT
			bb.code
		FROM
			business_listing_boosters lb
		JOIN
			business_boosters bb ON lb.booster_id = bb.id
		WHERE
			lb.listing_id = ?
	`

	err = r.db.SelectContext(ctx, &res.Boosters, r.db.Rebind(query), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListing - Failed to query boosters")
		return res, err
	}

	return res, nil
}
