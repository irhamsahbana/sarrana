package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"
	"time"

	"github.com/rs/zerolog/log"
)

func (c *crownerRepo) ListReservedEvents(ctx context.Context, req *dto.ListReservedEventRequest) (dto.ListReservedEventResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		dto.ListReservedItem
	}

	var (
		res  = dto.ListReservedEventResponse{}
		arg  = make(map[string]any)
		data = make([]dao, 0)
	)
	res.Items = make([]dto.ListReservedItem, 0)
	res.Meta.Page = req.Page
	res.Meta.Paginate = req.Paginate

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.city_id,
			ci.state_id AS province_id,
			ci.name AS city,
			st.name AS province,
			c.title,
			c.slug,
			ce.date_time,
			tz.tz_identifier,
			tz.gmt_offset,
			c.image_url,
			c.created_at,
			c.updated_at
		FROM
			crowners_event_rsvps cer
		LEFT JOIN
			crowners c ON c.id = cer.crowner_id
		LEFT JOIN
			crowners_event_listings ce ON ce.crowner_id = c.id
		LEFT JOIN
			timezones tz ON tz.id = ce.timezone_id
		LEFT JOIN
			cities ci ON ci.id = c.city_id
		LEFT JOIN
			states st ON st.id = ci.state_id
		WHERE
			cer.user_id = :user_id
			AND c.listing_type = 1
			AND c.is_visible = TRUE
			AND c.acceptance_status = 2
			AND ce.date_time >= NOW()
			AND c.deleted_at IS NULL
	`

	arg["user_id"] = req.UserId

	if req.SortBy != "" {
		switch req.SortBy {
		case "newest":
			query += ` ORDER BY cer.id DESC`
		case "oldest":
			query += ` ORDER BY cer.id ASC`
		default:
			query += ` ORDER BY cer.id DESC`
		}
	}

	query += ` LIMIT :paginate OFFSET :offset`
	arg["paginate"] = req.Paginate
	arg["offset"] = (req.Page - 1) * req.Paginate

	nstmt, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListReservedEvents failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListReservedEvents failed to select named context")
		return res, err
	}

	for _, d := range data {
		datetimeTime, err := time.Parse(time.RFC3339, d.DateTime)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListReservedEvents failed to parse datetime")
			return res, err
		}
		d.DateTime = datetimeTime.UTC().Format(time.DateTime)

		res.Items = append(res.Items, d.ListReservedItem)
		res.Meta.TotalData = d.TotalData
	}
	res.Meta.CountTotalPage()

	return res, nil
}
