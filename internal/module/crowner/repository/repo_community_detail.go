package repository

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
)

func (c *crownerRepo) DetailCommunity(ctx context.Context, req *dto.DetailCommunityRequest) (domain.DetailCommunityResult, error) {
	var (
		arg = make(map[string]any)
		res = domain.DetailCommunityResult{}
	)
	query := `
		SELECT
			c.id,
			c.user_id,
			c.city_id,
			ct.state_id AS province_id,
			c.title,
			ct.name AS city,
			st.name AS province,
			c.address,
			c.latitude,
			c.longitude,
			c.about,
			c.acceptance_status,
			c.is_visible,
			c.image_url,
			c.image_filename,
			c.created_at,
			c.updated_at,
			ccl.follower_counter
		FROM
			crowners c
		LEFT JOIN
			crowners_community_listings ccl ON c.id = ccl.crowner_id
		LEFT JOIN
			cities ct ON c.city_id = ct.id
		LEFT JOIN
			states st ON ct.state_id = st.id
		WHERE
			c.listing_type = 2
			AND c.id = :id
	`
	arg["id"] = req.Id

	if !req.WithSoftDeleted {
		query += "AND c.deleted_at IS NULL"
	}

	if req.Role != "superadmin" && req.Role != "admin" {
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
		)`
		arg["user_id"] = req.UserId
	}

	nstmt, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailCommunity failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.GetContext(ctx, &res, arg)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repository::crownerRepo-DetailCommunity community not found")
			return res, errmsg.NewHttpErrors(404, errmsg.WithErrors("id", "community not found."))
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailCommunity failed to get named context")
		return res, err
	}

	query = `
		SELECT
			t.id,
			t.title
		FROM
			crowners_tags ct
		LEFT JOIN
			tags t ON ct.tag_id = t.id
		WHERE
			ct.crowner_id = $1
	`

	err = c.db.SelectContext(ctx, &res.Tags, query, res.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailCommunity failed to select context")
		return res, err
	}

	return res, nil
}
