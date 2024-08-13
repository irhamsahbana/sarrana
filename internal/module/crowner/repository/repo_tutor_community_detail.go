package repository

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) DetailCommunityTutor(ctx context.Context, req *dto.DetailCommunityTutorRequest) (domain.DetailCommunityTutorResult, error) {
	var (
		res = domain.DetailCommunityTutorResult{}
		arg = make(map[string]any)
	)

	query := `
		SELECT
			c.id,
			c.user_id,
			c.city_id,
			ci.state_id AS province_id,
			ci.name AS city,
			st.name AS province,
			u.first_name || ' ' || u.last_name AS host_name,
			ud.profile_picture_url AS host_picture_url,
			c.title,
			c.address,
			c.latitude,
			c.longitude,
			c.about,
			c.acceptance_status,
			c.is_visible,
			c.image_url,
			c.image_filename,
			ct.hourly_rate,
			c.interest_counter,
			c.created_at,
			c.updated_at
		FROM
			crowners c
		LEFT JOIN
			users u ON c.user_id = u.id
		LEFT JOIN
			user_details ud ON u.id = ud.user_id
		LEFT JOIN
			cities ci ON c.city_id = ci.id
		LEFT JOIN
			states st ON ci.state_id = st.id
		LEFT JOIN
			crowners_community_tutor_listings ct ON c.id = ct.crowner_id
		WHERE
			c.id = :id
			AND c.listing_type = 3
	`
	arg["id"] = req.Id

	if !req.WithSoftDeleted {
		query += "AND c.deleted_at IS NULL"
	}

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
						WHEN c.user_id = :user_id THEN 1
						WHEN c.user_id != :user_id AND c.acceptance_status = 2 THEN 1
						ELSE 0
					END
				)
			)
		`
		arg["user_id"] = req.UserId
	}

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailCommunityTutor failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.GetContext(ctx, &res, arg)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repository::crownerRepo-DetailCommunityTutor crowner not found")
			return res, errmsg.NewHttpErrors(404, errmsg.WithErrors("id", "community tutor not found."))
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailCommunityTutor failed to get named context")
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
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailCommunityTutor failed to select context")
		return res, err
	}

	return res, nil
}
