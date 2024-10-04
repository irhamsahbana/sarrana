package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"fmt"

	"github.com/rs/zerolog/log"
)

func (c *crownerRepo) DetailPublicCommunityTutor(ctx context.Context, req *dto.DetailPublicCommunityTutorRequest) (dto.DetailPublicCommunityTutorResponse, error) {
	var (
		res = dto.DetailPublicCommunityTutorResponse{}
	)

	query := `
		SELECT
			c.id,
			c.user_id,
			c.city_id,
			ci.state_id AS province_id,
			st.name AS province,
			c.slug,
			c.title,
			u.id AS host_id,
			u.first_name || ' ' || u.last_name AS host_name,
			ud.profile_picture_url AS host_picture_url,
			ci.name AS city,
			st.name AS province,
			ct.hourly_rate,
			c.about,
			c.image_url,
			c.created_at,
			c.updated_at
		FROM
			crowners c
		LEFT JOIN
			users u ON c.user_id = u.id
		LEFT JOIN
			user_details ud ON u.id = ud.user_id
		LEFT JOIN
			crowners_community_tutor_listings ct ON ct.crowner_id = c.id
		LEFT JOIN
			cities ci ON ci.id = c.city_id
		LEFT JOIN
			states st ON st.id = ci.state_id
		WHERE
			c.id = $1
			AND c.deleted_at IS NULL
			AND c.listing_type = 3
			AND c.acceptance_status = 2
			AND c.is_visible = true
	`

	err := c.db.GetContext(ctx, &res, query, req.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repo::DetailPublicCommunityTutor - failed to get context")
			return res, errmsg.NewHttpErrors(404, errmsg.WithMessage("Community Tutor not found"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::DetailPublicCommunityTutor - failed to get context")
		return res, err
	}

	if res.HourlyRate == 0 {
		res.HourlyRateFormatted = "Free Tutor"
	} else {
		res.HourlyRateFormatted = fmt.Sprintf("$%.2f", res.HourlyRate)
	}

	res.Tags = make([]dto.PublicTag, 0)
	query = `
		SELECT
			t.id,
			t.title
		FROM
			crowners_tags ct
		LEFT JOIN
			tags t ON t.id = ct.tag_id
		WHERE
			ct.crowner_id = $1
	`

	err = c.db.SelectContext(ctx, &res.Tags, query, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DetailPublicCommunityTutor - failed to select context")
		return res, err
	}

	return res, nil
}
