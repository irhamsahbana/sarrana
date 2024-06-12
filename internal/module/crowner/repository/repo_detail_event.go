package repository

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) DetailEvent(ctx context.Context, req *dto.DetailPubEventRequest) (domain.DetailEventResult, error) {
	var (
		res domain.DetailEventResult
		arg = make(map[string]any)
	)

	query := `
		SELECT
			cr.id,
			cr.title,
			cr.city_id,
			cr.address,
			cr.latitude,
			cr.user_id,
			cr.longitude,
			cr.about,
			cr.acceptance_status,
			cr.is_visible,
			cr.image_url,
			cr.image_filename,
			cr.created_at,
			cr.updated_at,
			ci.state_id AS province_id,
			ci.name as city,
			ce.date_time,
			ce.timezone_id,
			ce.rsvp_counter,
			ce.interest_counter,
			ce.price,
			st.name as province,
			u.first_name,
			u.last_name,
			tz.tz_identifier,
			tz.gmt_offset,
			cc.id as community_id,
			cc.title as community_name
		FROM
			crowners cr
		LEFT JOIN
			users u ON cr.user_id = u.id
		LEFT JOIN
			cities ci ON cr.city_id = ci.id
		LEFT JOIN
			states st ON ci.state_id = st.id
		LEFT JOIN
			crowners_event_listings ce ON cr.id = ce.crowner_id
		LEFT JOIN
			crowners cc ON ce.community_id = cc.id
		LEFT JOIN
			timezones tz ON ce.timezone_id = tz.id
		WHERE
			cr.listing_type = 1
			AND cr.id = :id
	`
	arg["id"] = req.EventId

	if req.Role != "admin" && req.Role != "superadmin" {
		// if user is not admin, then user_id is required (user role is client)
		// if client that login is not have this crowner,
		// then can't see this crowner if this crowner is not visible and not accepted
		// if client that login is have this crowner,
		// then can see this crowner even if this crowner is not visible and not accepted

		query += `
		AND (
			1 = (
				CASE
					WHEN cr.user_id != :user_id THEN
						CASE
							WHEN
								cr.acceptance_status = 2 AND cr.is_visible = TRUE THEN 1
							ELSE 0
						END
					ELSE
						1
				END
			)
		)`

		arg["user_id"] = req.UserId
	}

	if !req.WithSoftDeleted {
		query += " AND cr.deleted_at IS NULL"
	}

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailEvent failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.GetContext(ctx, &res, arg)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repository::crownerRepo-DetailEvent event not found")
			return res, errmsg.NewHttpErrors(404, "id", "event not found.")
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailEvent failed to execute named context")
		return res, err
	}

	query = `
		SELECT
			t.id, t.title
		FROM
			crowners_tags ct
		LEFT JOIN
			tags t ON ct.tag_id = t.id
		WHERE
			ct.crowner_id = $1
	`

	err = r.db.SelectContext(ctx, &res.Tags, query, res.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailEvent failed to execute named context")
		return res, err
	}

	return res, nil
}
