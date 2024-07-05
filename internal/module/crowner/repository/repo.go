package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/crowner/ports"
	"fmt"

	"codebase-app/internal/module/crowner/dto"
	"context"

	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type crownerRepo struct {
	db      *sqlx.DB
	storage *s3.Client
}

func NewCrownerRepo() ports.CrownerRepository {
	return &crownerRepo{
		db:      adapter.Adapters.CrownersPostgres,
		storage: adapter.Adapters.CrownersStorage,
	}
}

func (c *crownerRepo) Dashboard(ctx context.Context, req *dto.DashboardRequest) (dto.DashboardResponse, error) {
	var (
		res = dto.DashboardResponse{}
	)

	res.Events = make([]dto.DashboardEvent, 0)
	res.CommunityEvents = make([]dto.DashboardEvent, 0)
	res.Communities = make([]dto.DashboardCommunity, 0)
	res.CommunityTutors = make([]dto.DashboardCommunityTutor, 0)

	if req.Events > 0 {
		query := `
			SELECT
				c.id,
				ci.id AS city_id,
				st.id AS province_id,
				c.title,
				ci.name AS city,
				st.name AS province,
				c.image_url,
				ce.price,
				ce.date_time,
				tz.gmt_offset,
				CASE
					WHEN c.acceptance_status = 1 THEN 'idle'
					WHEN c.acceptance_status = 2 THEN 'accepted'
					WHEN c.acceptance_status = 3 THEN 'rejected'
					ELSE 'unknown'
				END AS acceptance_status
			FROM
				crowners c
			LEFT JOIN
				crowners_event_listings ce ON ce.crowner_id = c.id
			LEFT JOIN
				timezones tz ON tz.id = ce.timezone_id
			LEFT JOIN
				cities ci ON ci.id = c.city_id
			LEFT JOIN
				states st ON st.id = ci.state_id
			WHERE
				c.deleted_at IS NULL
				AND c.listing_type = 1
				AND ce.date_time >= NOW()
				AND ce.community_id IS NULL
				AND c.user_id = $1
			ORDER BY
				ce.date_time ASC
			LIMIT $2
		`

		rows, err := c.db.QueryxContext(ctx, query, req.UserId, req.Events)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to query row context")
			return res, err
		}

		for rows.Next() {
			var event dto.DashboardEvent

			err := rows.StructScan(&event)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to struct scan")
				return res, err
			}

			if event.Price == 0 {
				event.PriceFormatted = "Free Event"
			} else {
				event.PriceFormatted = fmt.Sprintf("$%.2f", event.Price)
			}

			t, err := time.Parse(time.RFC3339, event.DateTime)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to parse time")
				return res, err
			}
			event.DateTime = t.Format(time.DateTime)

			res.Events = append(res.Events, event)
		}
	}

	if req.CommunityEvents > 0 {
		query := `
			SELECT
				c.id,
				ci.id AS city_id,
				st.id AS province_id,
				c.title,
				ci.name AS city,
				st.name AS province,
				c.image_url,
				ce.price,
				ce.date_time,
				tz.gmt_offset,
				CASE
					WHEN c.acceptance_status = 1 THEN 'idle'
					WHEN c.acceptance_status = 2 THEN 'accepted'
					WHEN c.acceptance_status = 3 THEN 'rejected'
					ELSE 'unknown'
				END AS acceptance_status
			FROM
				crowners c
			LEFT JOIN
				crowners_event_listings ce ON ce.crowner_id = c.id
			LEFT JOIN
				timezones tz ON tz.id = ce.timezone_id
			LEFT JOIN
				cities ci ON ci.id = c.city_id
			LEFT JOIN
				states st ON st.id = ci.state_id
			WHERE
				c.deleted_at IS NULL
				AND c.listing_type = 1
				AND ce.date_time >= NOW()
				AND ce.community_id IS NOT NULL
				AND c.user_id = $1
			ORDER BY
				ce.date_time ASC
			LIMIT $2
		`

		rows, err := c.db.QueryxContext(ctx, query, req.UserId, req.CommunityEvents)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to query row context")
			return res, err
		}

		for rows.Next() {
			var event dto.DashboardEvent
			err := rows.StructScan(&event)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to struct scan")
				return res, err
			}

			if event.Price == 0 {
				event.PriceFormatted = "Free Event"
			} else {
				event.PriceFormatted = fmt.Sprintf("$%.2f", event.Price)
			}

			t, err := time.Parse(time.RFC3339, event.DateTime)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to parse time")
				return res, err
			}
			event.DateTime = t.Format(time.DateTime)

			res.CommunityEvents = append(res.CommunityEvents, event)
		}
	}

	if req.Communities > 0 {
		query := `
			SELECT
				c.id,
				ci.id AS city_id,
				st.id AS province_id,
				c.title,
				ci.name AS city,
				st.name AS province,
				c.image_url,
				CASE
					WHEN c.acceptance_status = 1 THEN 'idle'
					WHEN c.acceptance_status = 2 THEN 'accepted'
					WHEN c.acceptance_status = 3 THEN 'rejected'
					ELSE 'unknown'
				END AS acceptance_status
			FROM
				crowners c
			LEFT JOIN
				cities ci ON ci.id = c.city_id
			LEFT JOIN
				states st ON st.id = ci.state_id
			WHERE
				c.deleted_at IS NULL
				AND c.listing_type = 2
				AND c.user_id = $1
			LIMIT $2
		`

		rows, err := c.db.QueryxContext(ctx, query, req.UserId, req.Communities)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to query row context")
			return res, err
		}

		for rows.Next() {
			var community dto.DashboardCommunity
			err := rows.StructScan(&community)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to struct scan")
				return res, err
			}

			res.Communities = append(res.Communities, community)
		}
	}

	if req.CommunityTutors > 0 {
		query := `
			SELECT
				c.id,
				ci.id AS city_id,
				st.id AS province_id,
				c.title,
				ci.name AS city,
				st.name AS province,
				c.image_url,
				ct.hourly_rate,
				CASE
					WHEN c.acceptance_status = 1 THEN 'idle'
					WHEN c.acceptance_status = 2 THEN 'accepted'
					WHEN c.acceptance_status = 3 THEN 'rejected'
					ELSE 'unknown'
				END AS acceptance_status
			FROM
				crowners c
			LEFT JOIN
				crowners_community_tutor_listings ct ON ct.crowner_id = c.id
			LEFT JOIN
				cities ci ON ci.id = c.city_id
			LEFT JOIN
				states st ON st.id = ci.state_id
			WHERE
				c.deleted_at IS NULL
				AND c.listing_type = 3
				AND c.user_id = $1
			LIMIT $2
		`

		rows, err := c.db.QueryxContext(ctx, query, req.UserId, req.CommunityTutors)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to query row context")
			return res, err
		}

		for rows.Next() {
			var communityTutor dto.DashboardCommunityTutor
			err := rows.StructScan(&communityTutor)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to struct scan")
				return res, err
			}

			if communityTutor.HourlyRate == 0 {
				communityTutor.HourlyRateFormatted = "Free Tutor"
			} else {
				communityTutor.HourlyRateFormatted = fmt.Sprintf("$%.2f", communityTutor.HourlyRate)
			}

			res.CommunityTutors = append(res.CommunityTutors, communityTutor)
		}
	}

	return res, nil
}
