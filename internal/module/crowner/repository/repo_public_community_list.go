package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/rs/zerolog/log"
)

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
		log.Error().Err(err).Any("payload", req).Msg("repo::ListPublicCommunities - failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ListPublicCommunities - failed to select context")
		return res, err
	}

	for _, item := range data {
		res.Items = append(res.Items, item.ListCommunityPublic)
		res.Meta.TotalData = item.TotalData
	}

	res.Meta.CountTotalPage()

	return res, nil
}
