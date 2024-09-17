package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"
	"fmt"

	"github.com/rs/zerolog/log"
)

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
		log.Error().Err(err).Any("payload", req).Msg("repo::ListPublicCommunityTutors - failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ListPublicCommunityTutors - failed to select context")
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
