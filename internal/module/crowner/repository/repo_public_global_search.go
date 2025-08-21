package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/rs/zerolog/log"
)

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
		log.Error().Err(err).Any("payload", req).Msg("repo::GlobalSearch - failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &res.Related, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GlobalSearch - failed to select context")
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
		log.Error().Err(err).Any("payload", req).Msg("repo::GlobalSearch - failed to prepare named context")
		return res, err
	}
	defer nstmt2.Close()

	err = nstmt2.GetContext(ctx, &res, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GlobalSearch - failed to get context")
		return res, err
	}

	return res, nil
}
