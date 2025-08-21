package repository

import (
	"codebase-app/internal/module/user/entity"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

func (r *userRepo) GetProfileInterests(ctx context.Context, req *entity.GetProfileInterestsRequest) (entity.GetProfileInterestsResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.InterestItem
	}

	var (
		res  = entity.GetProfileInterestsResponse{}
		data = make([]dao, 0)
	)
	res.Items = make([]entity.InterestItem, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			ci.id AS city_id,
			ci.state_id AS province_id,
			ci.name AS city,
			st.name AS province,
			c.title,
			c.slug,
			c.image_url,
			CASE
				WHEN c.listing_type = 1 THEN 'events'
				WHEN c.listing_type = 2 THEN 'communities'
				WHEN c.listing_type = 3 THEN 'community_tutors'
				ELSE 'unknown'
			END AS listing_type,
			CASE
				WHEN c.listing_type = 1 THEN 'events'
				WHEN c.listing_type = 2 THEN 'communities'
				WHEN c.listing_type = 3 THEN 'community tutors'
				ELSE 'unknown'
			END AS listing_type_formatted
		FROM
			crowners_users_interests cui
		LEFT JOIN crowners c ON c.id = cui.crowner_id
		LEFT JOIN cities ci ON ci.id = c.city_id
		LEFT JOIN states st ON st.id = ci.state_id
		LEFT JOIN crowners_event_listings cel ON cel.crowner_id = c.id
		WHERE
			cui.user_id = ?
			AND c.deleted_at IS NULL
			AND c.is_visible = TRUE
			AND c.acceptance_status = 2
			AND c.user_id != ?
			AND TRUE = (
				CASE
					WHEN c.listing_type = 1 THEN cel.date_time >= NOW()
					ELSE TRUE
				END
			)
		LIMIT ? OFFSET ?
	`

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query),
		req.UserId, req.UserId,
		req.Paginate, (req.Page-1)*req.Paginate,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetProfileInterests failed to list interests")
		return res, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.InterestItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}

func (r *userRepo) GetProfileEvents(ctx context.Context, req *entity.GetProfileEventsRequest) (entity.GetProfileEventsResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.EventItem
	}

	var (
		res        = entity.GetProfileEventsResponse{}
		data       = make([]dao, 0)
		crownerIds = make([]string, 0)
	)
	res.Items = make([]entity.EventItem, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.city_id,
			ci.state_id AS province_id,
			cel.timezone_id,
			cel.community_id,
			ci.name AS city,
			st.name AS province,
			tz.tz_identifier AS timezone_identifier,
			tz.gmt_offset,
			c.latitude,
			c.longitude,
			co.title AS community_name,
			c.title,
			TO_CHAR(cel.date_time, 'YYYY-MM-DD HH24:MI:SS') AS date_time,
			cel.price,
			CASE
				WHEN cel.price = 0 THEN 'Free'
				ELSE ROUND(cel.price, 2)::text
			END AS price_formatted,
			c.slug,
			c.image_url,
			c.created_at,
			c.updated_at
		FROM
			crowners c
		LEFT JOIN crowners_event_listings cel ON cel.crowner_id = c.id
		LEFT JOIN cities ci ON ci.id = c.city_id
		LEFT JOIN states st ON st.id = ci.state_id
		LEFT JOIN timezones tz ON tz.id = cel.timezone_id
		LEFT JOIN crowners co ON co.id = cel.community_id
		WHERE
			c.listing_type = 1
			AND c.is_visible = TRUE
			AND c.deleted_at IS NULL
			AND cel.date_time >= NOW()
			AND c.user_id = ?
		LIMIT ? OFFSET ?
	`

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), req.UserId, req.Paginate, (req.Page-1)*req.Paginate)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetProfileEvents - failed to list events")
		return res, err
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	for _, d := range data {
		res.Items = append(res.Items, d.EventItem)
		crownerIds = append(crownerIds, d.Id)
	}

	if len(crownerIds) > 0 {
		tags, err := r.CrownerTags(ctx, crownerIds)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::GetProfileEvents - failed to get crowner tags")
			return res, err
		}

		for i, item := range res.Items {
			res.Items[i].Tags = tags[item.Id]
		}
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}

func (r *userRepo) GetProfileCommunities(ctx context.Context, req *entity.GetProfileCommunitiesRequest) (entity.GetProfileCommunitiesResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.CommunityItem
	}

	var (
		res        = entity.GetProfileCommunitiesResponse{}
		data       = make([]dao, 0)
		crownerIds = make([]string, 0)
	)
	res.Items = make([]entity.CommunityItem, 0)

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
		LEFT JOIN cities ci ON ci.id = c.city_id
		LEFT JOIN states st ON st.id = ci.state_id
		WHERE
			c.listing_type = 2
			AND c.deleted_at IS NULL
			AND c.user_id = ?
		LIMIT ? OFFSET ?
	`

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), req.UserId, req.Paginate, (req.Page-1)*req.Paginate)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetProfileCommunities - failed to list communities")
		return res, err
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	for _, d := range data {
		res.Items = append(res.Items, d.CommunityItem)
		crownerIds = append(crownerIds, d.Id)
	}

	if len(crownerIds) > 0 {
		tags, err := r.CrownerTags(ctx, crownerIds)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::GetProfileCommunities - failed to get crowner tags")
			return res, err
		}

		for i, item := range res.Items {
			res.Items[i].Tags = tags[item.Id]
		}
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil

}

func (r *userRepo) GetProfileCommunityTutors(ctx context.Context, req *entity.GetProfileCommunityTutorsRequest) (entity.GetProfileCommunityTutorsResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.CommunityTutorItem
	}
	var (
		res        = entity.GetProfileCommunityTutorsResponse{}
		data       = make([]dao, 0)
		crownerIds = make([]string, 0)
	)
	res.Items = make([]entity.CommunityTutorItem, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.city_id,
			ci.state_id AS province_id,
			c.slug,
			c.title,
			ci.name AS city,
			cctl.hourly_rate,
			(
				CASE
					cctl.hourly_rate = 0
					WHEN TRUE THEN 'Free Tutor'
					ELSE ROUND(cctl.hourly_rate, 2)::text
				END
			) AS hourly_rate_formatted,
			st.name AS province,
			c.image_url,
			c.created_at,
			c.updated_at
		FROM
			crowners c
		LEFT JOIN crowners_community_tutor_listings cctl ON cctl.crowner_id = c.id
		LEFT JOIN cities ci ON ci.id = c.city_id
		LEFT JOIN states st ON st.id = ci.state_id
		WHERE
			c.listing_type = 3
			AND c.deleted_at IS NULL
			AND c.user_id = ?
		LIMIT ? OFFSET ?
	`

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query),
		req.UserId, req.Paginate, (req.Page-1)*req.Paginate)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetProfileCommunityTutors - failed to list community tutors")
		return res, err
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	for _, d := range data {
		res.Items = append(res.Items, d.CommunityTutorItem)
		crownerIds = append(crownerIds, d.Id)
	}

	if len(crownerIds) > 0 {
		tags, err := r.CrownerTags(ctx, crownerIds)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::GetProfileCommunityTutors - failed to get crowner tags")
			return res, err
		}

		for i, item := range res.Items {
			res.Items[i].Tags = tags[item.Id]
		}
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}

func (c *userRepo) CrownerTags(ctx context.Context, crownerIds []string) (map[string][]entity.Tag, error) {
	var (
		res  = make(map[string][]entity.Tag)
		data = make([]entity.TagResult, 0)
	)

	query := `
		SELECT
			ct.crowner_id,
			t.id,
			t.title
		FROM
			crowners_tags ct
		LEFT JOIN
			tags t ON t.id = ct.tag_id
		WHERE
			ct.crowner_id IN (?)
	`
	query, args, err := sqlx.In(query, crownerIds)
	if err != nil {
		log.Error().Err(err).Any("payload", crownerIds).Msg("repo::CrownerTags - failed to sqlx in")
		return res, err
	}

	query = c.db.Rebind(query)

	err = c.db.SelectContext(ctx, &data, query, args...)
	if err != nil {
		log.Error().Err(err).Any("payload", crownerIds).Msg("repo::CrownerTags - failed to select context")
		return res, err
	}

	for _, d := range data {
		res[d.CrownerId] = append(res[d.CrownerId], entity.Tag{
			Id:    d.Id,
			Title: d.Title,
		})
	}

	for _, crownerId := range crownerIds {
		if _, ok := res[crownerId]; !ok {
			res[crownerId] = make([]entity.Tag, 0)
		}
	}

	return res, nil
}
