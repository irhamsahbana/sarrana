package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"
	"strings"

	"github.com/rs/zerolog/log"
)

func (c *crownerRepo) ListInterests(ctx context.Context, req *dto.ListInterestRequest) (dto.ListInterestResponse, error) {
	type (
		dao struct {
			TotalData int `db:"total_data"`
			dto.InterestItem
		}
	)
	var (
		res  = dto.ListInterestResponse{}
		data = make([]dao, 0)
		arg  = make(map[string]any)
	)
	res.Items = make([]dto.InterestItem, 0)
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
			c.image_url,
			CASE
				WHEN c.listing_type = 1 THEN 'events'
				WHEN c.listing_type = 2 THEN 'communities'
				WHEN c.listing_type = 3 THEN 'community_tutors'
				ELSE 'unknown'
			END AS listing_type
		FROM
			crowners_users_interests cui
		LEFT JOIN
			crowners c ON c.id = cui.crowner_id
		LEFT JOIN
			cities ci ON ci.id = c.city_id
		LEFT JOIN
			states st ON st.id = ci.state_id
		WHERE
			cui.user_id = :user_id
			AND c.deleted_at IS NULL
	`
	arg["user_id"] = req.UserId

	if req.ListingType != "" {
		query += ` AND c.listing_type = :listing_type`
		arg["listing_type"] = req.ListingTypeInt
	}

	if req.Sort != "" {
		switch req.Sort {
		case "newest":
			query += ` ORDER BY cui.id DESC`
		case "oldest":
			query += ` ORDER BY cui.id ASC`
		}
	}

	query += ` LIMIT :paginate OFFSET :offset`
	arg["paginate"] = req.Paginate
	arg["offset"] = (req.Page - 1) * req.Paginate

	nstmt, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListInterests failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListInterests failed to select named context")
		return res, err
	}

	for _, d := range data {
		d.InterestItem.ListingTypeFormatted = strings.ReplaceAll(d.InterestItem.ListingType, "_", " ")
		res.Items = append(res.Items, d.InterestItem)
		res.Meta.TotalData = d.TotalData
	}

	res.Meta.CountTotalPage()

	return res, nil
}
