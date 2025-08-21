package repository

import (
	"codebase-app/internal/module/business/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *businessRepo) GetListings(ctx context.Context, req *entity.GetListingsReq) (entity.GetListingsResp, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.ListingItem
	}

	var (
		res  entity.GetListingsResp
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
			l.id,
			l.title,
			l.price,
			l.payment_type,
			ci.name AS city,
			st.name AS province,
			-- l.acceptance_status,
			CASE
				WHEN l.end_date < NOW() THEN 'expired'
				ELSE l.acceptance_status
			END AS acceptance_status,
			REPLACE(l.acceptance_status, '_', ' ') as acceptance_status_formatted,
			l.image_url,
			l.created_at,
			l.end_date,
			CASE
				WHEN ur.name = 'admin' OR ur.name = 'superadmin' THEN b.name
				ELSE NULL
			END AS business_name
			-- TO_CHAR(l.created_at, 'YYYY-MM-DD HH24:MI:SS') AS created_at
		FROM
			business_listings l
		JOIN
			businesses b ON l.business_id = b.id
		JOIN
			user_role ur ON 1 = 1
		JOIN
			cities ci ON l.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		WHERE
			l.deleted_at IS NULL
	`
	args = append(args, req.UserId)

	if req.Role != "admin" && req.Role != "superadmin" {
		query += ` AND b.user_id = ?`
		args = append(args, req.UserId)
	}

	if req.AcceptanceStatus != "" {
		if req.AcceptanceStatus == "expired" {
			query += ` AND l.end_date < NOW()`
		} else if req.AcceptanceStatus == "published" {
			query += ` AND l.acceptance_status = 'published' AND l.end_date >= NOW()`
		} else {
			query += ` AND l.acceptance_status = ?`
			args = append(args, req.AcceptanceStatus)
		}
	}

	if req.CommercialName != "" {
		query += ` AND b.name ILIKE ?`
		args = append(args, "%"+req.CommercialName+"%")
	}

	if req.Title != "" {
		query += ` AND l.title ILIKE ?`
		args = append(args, "%"+req.Title+"%")
	}

	if req.Role == "admin" || req.Role == "superadmin" {
		if req.IsNeedAction != "" {
			if req.IsNeedAction == "true" {
				query += ` AND (
					l.acceptance_status = 'awaiting_approval'
					OR l.is_edited = TRUE
				)`
			} else {
				query += ` AND (
					l.acceptance_status != 'awaiting_approval'
					AND l.is_edited = FALSE
				)`
			}
		}
	}

	sortByMap := map[string]string{
		"created_at": "l.created_at",
		"title":      "l.title",
	}

	query += ` ORDER BY ` + sortByMap[req.SortBy] + ` ` + req.SortType + ` LIMIT ? OFFSET ?`
	args = append(args, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListings - Failed to query")
		return entity.GetListingsResp{}, err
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
