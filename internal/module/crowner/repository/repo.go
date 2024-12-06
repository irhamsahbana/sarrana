package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/crowner/entity"
	"codebase-app/internal/module/crowner/ports"
	"fmt"

	"codebase-app/internal/module/crowner/dto"
	"context"

	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gosimple/slug"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

var _ ports.CrownerRepository = &crownerRepo{}

type crownerRepo struct {
	db      *sqlx.DB
	storage *s3.Client
}

func NewCrownerRepo() *crownerRepo {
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
			log.Error().Err(err).Any("payload", req).Msg("repo::Dashboard - failed to query row context")
			return res, err
		}

		for rows.Next() {
			var event dto.DashboardEvent

			err := rows.StructScan(&event)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::Dashboard - failed to struct scan")
				return res, err
			}

			if event.Price == 0 {
				event.PriceFormatted = "Free Event"
			} else {
				event.PriceFormatted = fmt.Sprintf("$%.2f", event.Price)
			}

			t, err := time.Parse(time.RFC3339, event.DateTime)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::Dashboard - failed to parse time")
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
			log.Error().Err(err).Any("payload", req).Msg("repo::Dashboard - failed to query row context")
			return res, err
		}

		for rows.Next() {
			var event dto.DashboardEvent
			err := rows.StructScan(&event)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::Dashboard - failed to struct scan")
				return res, err
			}

			if event.Price == 0 {
				event.PriceFormatted = "Free Event"
			} else {
				event.PriceFormatted = fmt.Sprintf("$%.2f", event.Price)
			}

			t, err := time.Parse(time.RFC3339, event.DateTime)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::Dashboard - failed to parse time")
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
			log.Error().Err(err).Any("payload", req).Msg("repo::Dashboard - failed to query row context")
			return res, err
		}

		for rows.Next() {
			var community dto.DashboardCommunity
			err := rows.StructScan(&community)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::Dashboard - failed to struct scan")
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
			log.Error().Err(err).Any("payload", req).Msg("repo::Dashboard - failed to query row context")
			return res, err
		}

		for rows.Next() {
			var communityTutor dto.DashboardCommunityTutor
			err := rows.StructScan(&communityTutor)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::Dashboard - failed to struct scan")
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

func (c *crownerRepo) GetLanding(ctx context.Context) (entity.GetLandingResponse, error) {
	type dao struct {
		Type string `db:"type"`
		entity.Crowner
	}
	var (
		res      = entity.GetLandingResponse{}
		data     = make([]dao, 0)
		EventIds = make([]string, 0)
	)
	res.Events = make([]entity.CrownerEvent, 0)
	res.Commercials = make([]entity.Commercial, 0)
	res.Communities = make([]entity.Crowner, 0)
	res.CommunityTutors = make([]entity.Crowner, 0)

	query := `
		(
			SELECT
				'event' AS type,
				c.id,
				c.title,
				c.slug,
				ci.name AS city,
				st.name AS province,
				c.image_url
			FROM
				crowners c
			LEFT JOIN
				cities ci ON ci.id = c.city_id
			LEFT JOIN
				states st ON st.id = ci.state_id
			LEFT JOIN
				crowners_event_listings cel ON cel.crowner_id = c.id
			WHERE
				c.deleted_at IS NULL
				AND c.listing_type = 1
				AND c.is_visible = true
				AND c.acceptance_status = 2
				AND cel.date_time >= NOW()
			ORDER BY
				c.updated_at DESC
			LIMIT 10
		)
		UNION ALL
		(
			SELECT
				'community' AS type,
				c.id,
				c.title,
				c.slug,
				ci.name AS city,
				st.name AS province,
				c.image_url
			FROM
				crowners c
			LEFT JOIN
				cities ci ON ci.id = c.city_id
			LEFT JOIN
				states st ON st.id = ci.state_id
			WHERE
				c.deleted_at IS NULL
				AND c.listing_type = 2
				AND c.is_visible = true
				AND c.acceptance_status = 2
			ORDER BY
				c.updated_at DESC
			LIMIT 10
		)
		UNION ALL
		(
			SELECT
				'community-tutor' AS type,
				c.id,
				c.title,
				c.slug,
				ci.name AS city,
				st.name AS province,
				c.image_url
			FROM
				crowners c
			LEFT JOIN
				cities ci ON ci.id = c.city_id
			LEFT JOIN
				states st ON st.id = ci.state_id
			WHERE
				c.deleted_at IS NULL
				AND c.listing_type = 3
				AND c.is_visible = true
				AND c.acceptance_status = 2
			ORDER BY
				c.updated_at DESC
			LIMIT 10
		)
	`

	err := c.db.SelectContext(ctx, &data, query)
	if err != nil {
		log.Error().Err(err).Msg("repo::GetLanding - failed to select context")
		return res, err
	}

	for _, d := range data {
		switch d.Type {
		case "event":
			res.Events = append(res.Events, entity.CrownerEvent{
				Crowner: d.Crowner,
			})
			EventIds = append(EventIds, d.Id)
		case "community":
			res.Communities = append(res.Communities, d.Crowner)
		case "community-tutor":
			res.CommunityTutors = append(res.CommunityTutors, d.Crowner)
		}
	}

	if len(EventIds) > 0 {
		type dao struct {
			CrownerId string `db:"crowner_id"`
			DateTime  string `db:"date_time"`
			GmtOffset string `db:"gmt_offset"`
			TzId      string `db:"tz_identifier"`
		}

		data := make([]dao, 0)
		dataMap := make(map[string]dao)
		query := `
			SELECT
				cel.crowner_id,
				TO_CHAR(cel.date_time, 'YYYY-MM-DD HH24:MI:SS') AS date_time,
				tz.gmt_offset,
				tz.tz_identifier
			FROM
				crowners_event_listings cel
			LEFT JOIN
				timezones tz ON tz.id = cel.timezone_id
			WHERE
				cel.crowner_id IN (?)
		`

		query, args, err := sqlx.In(query, EventIds)
		if err != nil {
			log.Error().Err(err).Msg("repo::GetLanding - failed to query in")
			return res, err
		}

		err = c.db.SelectContext(ctx, &data, c.db.Rebind(query), args...)
		if err != nil {
			log.Error().Err(err).Msg("repo::GetLanding - failed to select context")
			return res, err
		}

		for _, d := range data {
			dataMap[d.CrownerId] = d
		}

		for i, event := range res.Events {
			d, ok := dataMap[event.Id]
			if !ok {
				continue
			}

			res.Events[i].DateTime = d.DateTime
			res.Events[i].GmtOffset = d.GmtOffset
			res.Events[i].TzId = d.TzId
		}
	}

	query = `
		SELECT
			cl.id,
			cl.title,
			ci.name AS city,
			st.name AS province,
			cl.image_url,
			cm.name AS commercial_name,
			cs.name AS service_name
		FROM
			commercial_listings cl
		JOIN
			cities ci ON ci.id = cl.city_id
		JOIN
			states st ON st.id = ci.state_id
		JOIN
			commercials cm ON cm.id = cl.commercial_id
		JOIN
			commercial_services cs ON cs.id = cm.service_id
		WHERE
			cl.deleted_at IS NULL
			AND cl.acceptance_status = 'accepted'
			AND cl.end_date >= NOW()
			AND cl.is_edited = FALSE
		ORDER BY
			cl.updated_at DESC
		LIMIT 6
	`

	err = c.db.SelectContext(ctx, &res.Commercials, query)
	if err != nil {
		log.Error().Err(err).Msg("repo::GetLanding - failed to select context")
		return res, err
	}

	for i, commercial := range res.Commercials {
		res.Commercials[i].Slug = slug.Make(commercial.Title)
	}

	return res, nil
}
