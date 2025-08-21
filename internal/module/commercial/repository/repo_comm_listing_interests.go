package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) GetListingInterests(ctx context.Context, req *entity.GetListingInterestReq) (entity.GetListingInterestRes, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.ListingInterestItem
	}
	var (
		res  entity.GetListingInterestRes
		data = make([]dao, 0)
		args = make([]interface{}, 0)
	)
	res.Items = make([]entity.ListingInterestItem, 0)

	query := `
		WITH owner AS (
			SELECT c.user_id
			FROM commercial_listings cl
			JOIN commercials c ON cl.commercial_id = c.id
			WHERE cl.id = ?
		)
		SELECT
			COUNT(*) OVER() AS total_data,
			cui.user_id,
			u.email,
			u.first_name,
			u.last_name,
			ud.profile_picture_url
		FROM
			commercial_user_interests cui
		JOIN
			users u ON cui.user_id = u.id
		LEFT JOIN
			user_details ud ON u.id = ud.user_id
		WHERE
			cui.listing_id = ?
			AND ((SELECT user_id FROM owner) = ?)
	`
	args = append(args, req.ListingId, req.ListingId, req.UserId)

	query += `LIMIT ? OFFSET ?`
	args = append(args, req.Paginate, (req.Page-1)*req.Paginate)

	if err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListingInterests - failed to get listing interests")
		return res, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.ListingInterestItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}
