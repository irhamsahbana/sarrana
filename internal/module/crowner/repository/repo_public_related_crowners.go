package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) RelatedCrowners(ctx context.Context, req *dto.RelatedCrownersRequest) (dto.RelatedCrownersResponse, error) {
	var (
		res      = dto.RelatedCrownersResponse{}
		data     = make([]dto.RelatedCrowner, 0)
		tagsLen  = len(req.TagIds)
		queryTag string
	)
	res.Items = data

	query := `
		SELECT
			c.id,
			c.slug,
			c.title,
			c.image_url,
			ci.name AS city,
			st.name AS province,
			(
				CASE
					WHEN c.listing_type = 1 THEN cel.price
					WHEN c.listing_type = 3 THEN cctl.hourly_rate
					ELSE 0
				END
			) AS price,
			(
				CASE
					WHEN c.listing_type = 1 THEN
						(
							CASE
								WHEN cel.price = 0 THEN 'Free Event'
								ELSE ROUND(cel.price, 2)::text
							END
						)
					WHEN c.listing_type = 3 THEN
						(
							CASE
								WHEN cctl.hourly_rate = 0 THEN 'Free Tutor'
								ELSE ROUND(cctl.hourly_rate, 2)::text
							END
						)
					ELSE NULL
				END
			) AS price_formatted,
			(
				CASE
					WHEN c.listing_type = 1 THEN TO_CHAR(cel.date_time, 'YYYY-MM-DD HH24:MI:SS')
					ELSE NULL
				END
			) AS date_time,
			tz.tz_identifier AS timezone_identifier,
			tz.gmt_offset
		FROM
			crowners c
		LEFT JOIN
			cities ci ON ci.id = c.city_id
		LEFT JOIN
			states st ON st.id = ci.state_id
		LEFT JOIN
			crowners_event_listings cel ON cel.crowner_id = c.id
		LEFT JOIN
			timezones tz ON tz.id = cel.timezone_id
		LEFT JOIN
			crowners_community_tutor_listings cctl
			ON cctl.crowner_id = c.id
		WHERE
			c.deleted_at IS NULL
			AND c.acceptance_status = 2
			AND c.is_visible = TRUE
			AND (
				c.listing_type != 1 OR cel.date_time >= NOW()
			)
			AND c.id != ?
			AND c.listing_type = ?
	`
	args := make([]any, 0, tagsLen+1)
	args = append(args, req.ExcludeId)
	switch req.Type {
	case "events":
		args = append(args, 1)
	case "communities":
		args = append(args, 2)
	case "community-tutors":
		args = append(args, 3)
	}

	if tagsLen > 0 {
		queryTag += ` AND c.id IN (
			SELECT crowner_id FROM crowners_tags WHERE tag_id
			IN (`

		for i := range req.TagIds {
			if tagsLen-1 == i {
				queryTag += `?`
			} else {
				queryTag += `?, `
			}

			args = append(args, req.TagIds[i])
		}

		queryTag +=
			`)
		)`

		query += queryTag
	}

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RelatedCrowners - failed to get context")
		return res, err
	}

	res.Items = data

	if len(res.Items) == 0 {
		// remove query tag
		query = query[:len(query)-len(queryTag)]
		err = r.db.SelectContext(ctx, &data, r.db.Rebind(query), args[:2]...) // args[:2] is the exclude_id and listing_type
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::RelatedCrowners - failed to get context")
			return res, err
		}
	}

	res.Items = data

	return res, nil
}
