package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/crowner/ports"
	"codebase-app/pkg/errmsg"
	"database/sql"
	"fmt"

	"codebase-app/internal/module/crowner/dto"
	"context"

	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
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

func (c *crownerRepo) GlobalSearch(ctx context.Context, req *dto.GlobalSearchRequest) (dto.GlobalSearchResponse, error) {
	var (
		res = dto.GlobalSearchResponse{}
		arg = make(map[string]any)
	)
	res.Related = make([]dto.RelatedGlobalSearch, 0)

	query := `
		SELECT
			c.id,
			slug,
			title,
			CASE
				WHEN listing_type = 1 THEN 'events'
				WHEN listing_type = 2 THEN 'communities'
				WHEN listing_type = 3 THEN 'community_tutors'
				ELSE 'unknown'
			END AS listing_type,
			CASE
				WHEN listing_type = 1 THEN 'events'
				WHEN listing_type = 2 THEN 'communities'
				WHEN listing_type = 3 THEN 'community tutors'
				ELSE 'unknown'
			END AS listing_type_formatted
		FROM
			crowners c
		LEFT JOIN
			crowners_event_listings ce ON ce.crowner_id = c.id
		WHERE
			c.deleted_at IS NULL
			AND c.acceptance_status = 2
			AND c.is_visible = true
			AND c.title ILIKE '%' || :query || '%'
			AND (
				CASE
					WHEN c.listing_type = 1 THEN ce.date_time >= NOW()
					ELSE 1 = 1
				END
			)
		`
	arg["query"] = req.Query

	if req.LatStr != "" && req.LngStr != "" && req.RadStr != "" {
		query += ` AND ST_DWithin(coordinates, ST_GeographyFromText('SRID=4326;POINT(' || :lng || ' ' || :lat || ')'), :rad)`
		arg["lat"] = req.LatStr
		arg["lng"] = req.LngStr
		arg["rad"] = req.Rad * 1000 // convert km to m, because ST_DWithin use meter
	}

	query += ` LIMIT 5`

	nstmt, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-GlobalSearch failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &res.Related, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-GlobalSearch failed to select context")
		return res, err
	}

	// count total data for each listing type, based on query params if available``
	query = `
		WITH filtered_crowners AS (
			SELECT
				fc.title,
				CASE
					WHEN listing_type = 1 THEN 'events'
					WHEN listing_type = 2 THEN 'communities'
					WHEN listing_type = 3 THEN 'community_tutors'
				END AS listing_category
			FROM
				crowners fc
			LEFT JOIN
			 	crowners_event_listings ce ON ce.crowner_id = fc.id
			WHERE
				fc.deleted_at IS NULL
				AND fc.acceptance_status = 2
				AND fc.is_visible = true
				AND (
					CASE
						WHEN fc.listing_type = 1 THEN ce.date_time >= NOW()
						ELSE 1 = 1
					END
				)
		)
		SELECT
			COUNT(CASE WHEN listing_category = 'events' THEN 1 END) AS events,
			COUNT(CASE WHEN listing_category = 'communities' THEN 1 END) AS communities,
			COUNT(CASE WHEN listing_category = 'community_tutors' THEN 1 END) AS community_tutors
		FROM
			filtered_crowners
		WHERE
			1 = 1
			AND title ILIKE '%' || :query || '%'
	`
	if req.LatStr != "" && req.LngStr != "" && req.RadStr != "" {
		query += ` AND ST_DWithin(coordinates, ST_GeographyFromText('SRID=4326;POINT(' || :lng || ' ' || :lat || ')'), :rad)`
	}

	nstmt2, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-GlobalSearch failed to prepare named context")
		return res, err
	}
	defer nstmt2.Close()

	err = nstmt2.GetContext(ctx, &res, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-GlobalSearch failed to get context")
		return res, err
	}

	return res, nil
}

func (c *crownerRepo) ListPublicCommunities(ctx context.Context, req *dto.ListPublicCommunityRequest) (dto.ListPublicCommunityResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		dto.ListCommunityPublic
	}

	var (
		res  = dto.ListPublicCommunityResponse{}
		arg  = make(map[string]any)
		data = make([]dao, 0)
	)
	res.Meta.Page = req.Page
	res.Meta.Paginate = req.Paginate
	res.Items = make([]dto.ListCommunityPublic, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.city_id,
			ci.state_id AS province_id,
			c.slug,
			c.title,
			ci.name AS city,
			st.name AS province,
			c.image_url,
			c.created_at,
			c.updated_at
		FROM
			crowners c
		LEFT JOIN
			cities ci ON ci.id = c.city_id
		LEFT JOIN
			states st ON st.id = ci.state_id
		WHERE
			c.listing_type = 2
			AND c.acceptance_status = 2
			AND c.is_visible = true
			AND c.deleted_at IS NULL
	`

	if req.CityId != "" {
		query += ` AND c.city_id = :city_id`
		arg["city_id"] = req.CityId
	}

	if req.Title != "" {
		query += ` AND c.title ILIKE '%' || :title || '%'`
		arg["title"] = req.Title
	}

	if req.LatStr != "" && req.LngStr != "" && req.RadStr != "" {
		query += ` AND ST_DWithin(c.coordinates, ST_GeographyFromText('SRID=4326;POINT(' || :lng || ' ' || :lat || ')'), :rad)`
		arg["lat"] = req.LatStr
		arg["lng"] = req.LngStr
		arg["rad"] = req.Rad * 1000 // convert km to m, because ST_DWithin use meter
	}

	if len(req.TagIds) > 0 {
		var tagIds string
		for i, tagId := range req.TagIds {
			tagIds += "'" + tagId + "'"
			if i < len(req.TagIds)-1 {
				tagIds += ","
			}
		}
		query += ` AND c.id IN (
			SELECT
				crowner_id
			FROM
				crowners_tags
			WHERE
				tag_id IN (` + tagIds + `)
		)
		`
		arg["tag_ids"] = req.TagIds
	}

	sortByMap := map[string]string{
		"latest": `c.id DESC`,
		"oldest": `c.id ASC`,
		"title":  `c.title ` + req.SortType,
	}

	if sortBy, ok := sortByMap[req.SortBy]; !ok {
		query += ` ORDER BY c.created_at DESC`
	} else {
		query += ` ORDER BY ` + sortBy
	}

	query += ` LIMIT :limit OFFSET :offset`
	arg["limit"] = req.Paginate
	arg["offset"] = (req.Page - 1) * req.Paginate

	nstmt, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListPublicCommunities failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListPublicCommunities failed to select context")
		return res, err
	}

	for _, item := range data {
		res.Items = append(res.Items, item.ListCommunityPublic)
		res.Meta.TotalData = item.TotalData
	}

	res.Meta.CountTotalPage()

	return res, nil
}

func (c *crownerRepo) DetailPublicCommunity(ctx context.Context, req *dto.DetailPublicCommunityRequest) (dto.DetailPublicCommunityResponse, error) {
	var (
		res = dto.DetailPublicCommunityResponse{}
	)

	query := `
		SELECT
			c.id,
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
			c.address,
			c.latitude,
			c.longitude,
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
			cities ci ON ci.id = c.city_id
		LEFT JOIN
			states st ON st.id = ci.state_id
		WHERE
			c.id = $1
			AND c.deleted_at IS NULL
			AND c.listing_type = 2
			AND c.acceptance_status = 2
			AND c.is_visible = true
	`
	err := c.db.GetContext(ctx, &res, query, req.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicCommunity failed to get context")
			return res, errmsg.NewHttpErrors(404, errmsg.WithMessage("Community not found"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicCommunity failed to get context")
		return res, err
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
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicCommunity failed to select context")
		return res, err
	}

	return res, nil
}

func (c *crownerRepo) ListPublicCommunityTutors(ctx context.Context, req *dto.ListPublicCommunityTutorRequest) (dto.ListPublicCommunityTutorResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		dto.ListCommunityTutorPublic
	}

	var (
		res  = dto.ListPublicCommunityTutorResponse{}
		arg  = make(map[string]any)
		data = make([]dao, 0)
	)

	res.Meta.Page = req.Page
	res.Meta.Paginate = req.Paginate
	res.Items = make([]dto.ListCommunityTutorPublic, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.city_id,
			ci.state_id AS province_id,
			c.slug,
			c.title,
			ci.name AS city,
			st.name AS province,
			c.image_url,
			ct.hourly_rate,
			c.created_at,
			c.updated_at
		FROM
			crowners c
		LEFT JOIN
			crowners_community_tutor_listings ct ON ct.crowner_id = c.id
		LEFT JOIN
			cities ci ON ci.id = c.city_id
		LEFT JOIN
			states st ON st.id = ci.state_id
		WHERE
			c.listing_type = 3
			AND c.acceptance_status = 2
			AND c.is_visible = true
			AND c.deleted_at IS NULL
	`

	if req.CityId != "" {
		query += ` AND c.city_id = :city_id`
		arg["city_id"] = req.CityId
	}

	if req.Title != "" {
		query += ` AND c.title ILIKE '%' || :title || '%'`
		arg["title"] = req.Title
	}

	if req.HourlyRateMin != "" {
		query += ` AND ct.hourly_rate >= :hourly_rate_min`
		arg["hourly_rate_min"] = req.HourlyRateMinNum
	}

	if req.HourlyRateMax != "" {
		query += ` AND ct.hourly_rate <= :hourly_rate_max`
		arg["hourly_rate_max"] = req.HourlyRateMaxNum
	}

	if req.LatStr != "" && req.LngStr != "" && req.RadStr != "" {
		query += ` AND ST_DWithin(c.coordinates, ST_GeographyFromText('SRID=4326;POINT(' || :lng || ' ' || :lat || ')'), :rad)`
		arg["lat"] = req.LatStr
		arg["lng"] = req.LngStr
		arg["rad"] = req.Rad * 1000 // convert km to m, because ST_DWithin use meter
	}

	if len(req.TagIds) > 0 {
		var tagIds string
		for i, tagId := range req.TagIds {
			tagIds += "'" + tagId + "'"
			if i < len(req.TagIds)-1 {
				tagIds += ","
			}
		}
		query += ` AND c.id IN (
			SELECT
				crowner_id
			FROM
				crowners_tags
			WHERE
				tag_id IN (` + tagIds + `)
		)
		`
		arg["tag_ids"] = req.TagIds
	}

	sortByMap := map[string]string{
		"latest":      `c.id DESC`,
		"oldest":      `c.id ASC`,
		"title":       `c.title ` + req.SortType,
		"hourly_rate": `ct.hourly_rate ` + req.SortType,
	}

	if sortBy, ok := sortByMap[req.SortBy]; !ok {
		query += ` ORDER BY c.created_at DESC`
	} else {
		query += ` ORDER BY ` + sortBy
	}

	query += ` LIMIT :limit OFFSET :offset`
	arg["limit"] = req.Paginate
	arg["offset"] = (req.Page - 1) * req.Paginate

	nstmt, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListPublicCommunityTutors failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListPublicCommunityTutors failed to select context")
		return res, err
	}

	for _, item := range data {
		if item.HourlyRate == 0 {
			item.HourlyRateFormatted = "Free Tutor"
		} else {
			item.HourlyRateFormatted = fmt.Sprintf("$%.2f", item.HourlyRate)
		}

		res.Items = append(res.Items, item.ListCommunityTutorPublic)
		res.Meta.TotalData = item.TotalData
	}

	res.Meta.CountTotalPage()

	return res, nil
}

func (c *crownerRepo) DetailPublicCommunityTutor(ctx context.Context, req *dto.DetailPublicCommunityTutorRequest) (dto.DetailPublicCommunityTutorResponse, error) {
	var (
		res = dto.DetailPublicCommunityTutorResponse{}
	)

	query := `
		SELECT
			c.id,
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
			log.Warn().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicCommunityTutor failed to get context")
			return res, errmsg.NewHttpErrors(404, errmsg.WithMessage("Community Tutor not found"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicCommunityTutor failed to get context")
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
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicCommunityTutor failed to select context")
		return res, err
	}

	return res, nil
}
