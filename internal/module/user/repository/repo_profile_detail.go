package repository

import (
	"codebase-app/internal/module/user/entity"
	"context"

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
		WHERE
			cui.user_id = ?
		LIMIT ? OFFSET ?
	`

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), req.UserId, req.Paginate, (req.Page-1)*req.Paginate)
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
		res  = entity.GetProfileEventsResponse{}
		data = make([]dao, 0)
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
			cel.date_time,
			cel.price,
			ROUND(cel.price, 2) AS price_formatted,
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
			AND c.deleted_at IS NULL
			AND c.user_id = ?
		LIMIT ? OFFSET ?
	`

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), req.UserId, req.Paginate, (req.Page-1)*req.Paginate)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetProfileEvents failed to list events")
		return res, err
	}

	if len(res.Items) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	for _, d := range data {
		res.Items = append(res.Items, d.EventItem)
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}

func (r *userRepo) GetProfileCommunities(ctx context.Context, req *entity.GetProfileCommunitiesRequest) (entity.GetProfileCommunitiesResponse, error) {
	var (
		res = entity.GetProfileCommunitiesResponse{}
	)
	res.Items = make([]entity.CommunityItem, 0)

	return res, nil
}

func (r *userRepo) GetProfileCommunityTutors(ctx context.Context, req *entity.GetProfileCommunityTutorsRequest) (entity.GetProfileCommunityTutorsResponse, error) {
	var (
		res = entity.GetProfileCommunityTutorsResponse{}
	)
	res.Items = make([]entity.CommunityTutorItem, 0)

	return res, nil
}
