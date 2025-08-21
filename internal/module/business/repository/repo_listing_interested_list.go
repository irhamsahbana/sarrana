package repository

import (
	"codebase-app/internal/module/business/entity"
	"context"

	"github.com/gosimple/slug"
	"github.com/rs/zerolog/log"
)

func (r *businessRepo) GetInterestedListings(ctx context.Context, req *entity.GetInterestedListingsReq) (entity.GetInterestedListingsResp, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.InterestedListingItem
	}
	var (
		res  entity.GetInterestedListingsResp
		data = make([]dao, 0)
		args = make([]any, 0)
	)
	res.Items = make([]entity.InterestedListingItem, 0)

	query := `
		WITH business AS (
			SELECT id FROM businesses WHERE user_id = ?
		)
		SELECT
			COUNT(*) OVER() AS total_data,
			l.id,
			l.title,
			l.hashtags,
			l.image_url,
			ci.name AS city,
			st.name AS province
		FROM
			business_listing_user_interests il
		JOIN
			business_listings l ON l.id = il.listing_id
		JOIN
			cities ci ON ci.id = l.city_id
		JOIN
			states st ON st.id = ci.state_id
		WHERE
			il.business_id = (SELECT id FROM business)
			AND l.deleted_at IS NULL
			AND l.is_edited = FALSE
			AND l.end_date > NOW()
		LIMIT ? OFFSET ?
	`
	args = append(args,
		req.UserId,
		req.Paginate, (req.Page-1)*req.Paginate,
	)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetInterestedListings - failed to get interested listings")
		return res, err
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	for _, d := range data {
		d.Slug = slug.Make(d.Title)
		res.Items = append(res.Items, d.InterestedListingItem)
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}
