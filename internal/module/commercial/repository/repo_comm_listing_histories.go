package repository

import (
	"context"

	"codebase-app/internal/module/commercial/entity"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) GetListingHistories(ctx context.Context, req *entity.GetListingHistoriesReq) (entity.GetListingHistoriesRes, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.ListingHistoryItem
	}
	var (
		res  entity.GetListingHistoriesRes
		data = make([]dao, 0)
		args = make([]interface{}, 0)
	)
	res.Items = make([]entity.ListingHistoryItem, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			clh.status,
			clh.description,
			clh.created_at
		FROM
			commercial_listing_histories clh
		JOIN
			commercial_listings cl ON clh.listing_id = cl.id
		JOIN
			commercials cm ON cl.commercial_id = cm.id
		JOIN
			users u ON cm.user_id = u.id
		WHERE
			clh.listing_id = ?
	`
	args = append(args, req.Id)

	if req.Role != "superadmin" && req.Role != "admin" {
		query += ` AND u.id = ?`
		args = append(args, req.UserId)
	}

	query += `
		ORDER BY
			clh.created_at DESC
		LIMIT ? OFFSET ?
	`
	args = append(args, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListingHistories - failed to get listing histories")
		return res, err
	}

	for _, item := range data {
		res.Items = append(res.Items, item.ListingHistoryItem)
	}

	if len(res.Items) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Paginate, req.Paginate, res.Meta.TotalData)

	return res, nil
}
