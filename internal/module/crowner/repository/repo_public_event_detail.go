package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
)

func (c *crownerRepo) DetailPublicEvent(ctx context.Context, req *dto.DetailPublicEventRequest) (dto.DetailPublicEventResponse, error) {
	var res = dto.DetailPublicEventResponse{}

	query := `
		SELECT
			c.id,
			c.city_id,
			c.user_id,
			ci.state_id AS province_id,
			ce.community_id,
			co.title AS community_name,
			co.slug AS community_slug,
			c.title,
			CASE
				WHEN ce.community_id IS NOT NULL THEN co.id
				ELSE u.id
			END AS host_id,
			CASE
				WHEN ce.community_id IS NOT NULL THEN co.title
				ELSE u.first_name || ' ' || u.last_name
			END AS host_name,
			CASE
				WHEN ce.community_id IS NOT NULL THEN co.image_url
				ELSE ud.profile_picture_url
			END AS host_picture_url,
			ci.name AS city,
			st.name AS province,
			tz.tz_identifier,
			tz.gmt_offset,
			c.address,
			c.latitude,
			c.longitude,
			c.about,
			c.image_url,
			ce.date_time,
			ce.price,
			c.slug,
			c.created_at,
			c.updated_at
		FROM
			crowners c
		LEFT JOIN
			users u ON c.user_id = u.id
		LEFT JOIN
			user_details ud ON u.id = ud.user_id
		LEFT JOIN
			crowners_event_listings ce ON ce.crowner_id = c.id
		LEFT JOIN
			cities ci ON ci.id = c.city_id
		LEFT JOIN
			timezones tz ON tz.id = ce.timezone_id
		LEFT JOIN
			states st ON st.id = ci.state_id
		LEFT JOIN
			crowners co ON co.id = ce.community_id
		WHERE
			c.id = $1
			AND c.listing_type = 1
			AND c.deleted_at IS NULL
			AND ce.date_time >= NOW()
	`

	err := c.db.GetContext(ctx, &res, query, req.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicEvent failed to get context")
			return res, errmsg.NewHttpErrors(404, errmsg.WithMessage("Event not found"))
		}

		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicEvent failed to get context")
		return res, err
	}

	if res.Price == 0 {
		res.PriceFormatted = "Free Event"
	} else {
		res.PriceFormatted = fmt.Sprintf("$%.2f", res.Price)
	}

	datetimeTime, err := time.Parse(time.RFC3339, res.DateTime)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicEvent failed to parse datetime")
		return res, err
	}
	res.DateTime = datetimeTime.Format(time.DateTime)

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
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicEvent failed to select context")
		return res, err
	}

	return res, nil
}
