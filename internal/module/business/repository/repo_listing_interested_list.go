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
		SELECT
			COUNT(*) OVER() AS total_data,
			li.id,
			li.title,
			li.image_url,
			li.city_id,
			ci.name AS city,
			ci.state_id AS province_id,
			st.name AS province
		FROM
			business_user_interests cui
		JOIN
			business_listings li ON li.id = cui.listing_id
		JOIN
			cities ci ON ci.id = li.city_id
		JOIN
			states st ON st.id = ci.state_id
		WHERE
			cui.user_id = ?
			AND li.deleted_at IS NULL
			AND li.is_edited = FALSE
			AND li.end_date > NOW()
		LIMIT ? OFFSET ?
	`
	args = append(args, req.UserId, req.Paginate, (req.Page-1)*req.Paginate)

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
		d.ListingType = "business_listings"
		d.ListingTypeFormatted = "business listings"
		res.Items = append(res.Items, d.InterestedListingItem)
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}
