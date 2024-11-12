package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) GetCommercialListings(ctx context.Context, req *entity.GetCommercialListingsReq) (entity.GetCommercialListingsRes, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.ListingItem
	}

	var (
		res  entity.GetCommercialListingsRes
		data = make([]dao, 0)
		args = make([]interface{}, 0)
	)
	res.Items = make([]entity.ListingItem, 0)

	query := `
		WITH user_role AS (
			SELECT
				r.name
			FROM
				users u
			JOIN
				roles r ON u.role_id = r.id
			WHERE
				u.id = ?
		)
		SELECT
			COUNT(*) OVER() AS total_data,
			cl.id,
			cl.title,
			ci.name AS city,
			st.name AS province,
			cl.acceptance_status,
			cl.is_published,
			cl.image_url,
			cl.created_at,
			CASE
				WHEN ur.name = 'admin' OR ur.name = 'superadmin' THEN cm.name
				ELSE NULL
			END AS commercial_name
			-- TO_CHAR(cl.created_at, 'YYYY-MM-DD HH24:MI:SS') AS created_at
		FROM
			commercial_listings cl
		JOIN
			commercials cm ON cl.commercial_id = cm.id
		JOIN
			user_role ur ON 1 = 1
		JOIN
			cities ci ON cl.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		WHERE
			cl.deleted_at IS NULL
	`
	args = append(args, req.UserId)

	if req.Role != "admin" && req.Role != "superadmin" {
		query += ` AND cm.user_id = ?`
		args = append(args, req.UserId)
	}

	if req.AcceptanceStatus != "all" {
		query += ` AND cl.acceptance_status = ?`
		args = append(args, req.AcceptanceStatus)
	}

	if req.IsPublished != "all" {
		query += ` AND cl.is_published = ?`
		args = append(args, req.IsPublished == "true")
	}

	if req.CommercialName != "" {
		query += ` AND cm.name ILIKE ?`
		args = append(args, "%"+req.CommercialName+"%")
	}

	if req.Title != "" {
		query += ` AND cl.title ILIKE ?`
		args = append(args, "%"+req.Title+"%")
	}

	sortByMap := map[string]string{
		"created_at": "cl.created_at",
		"title":      "cl.title",
	}

	query += ` ORDER BY ` + sortByMap[req.SortBy] + ` ` + req.SortType + ` LIMIT ? OFFSET ?`
	args = append(args, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetCommercialListings - Failed to query")
		return entity.GetCommercialListingsRes{}, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.ListingItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}
