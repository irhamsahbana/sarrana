package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) GetCommercials(ctx context.Context, req *entity.GetCommercialsReq) (entity.GetCommercialsRes, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.CommercialItem
	}

	var (
		res  entity.GetCommercialsRes
		data []dao
		args = make([]interface{}, 0)
	)
	res.Items = make([]entity.CommercialItem, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.name,
			ci.name AS city,
			st.name AS province,
			cs.name AS service_name,
			cs.is_accepted,
			c.created_at
		FROM
			commercials c
		JOIN cities ci ON c.city_id = ci.id
		JOIN states st ON ci.state_id = st.id
		JOIN commercial_services cs ON c.service_id = cs.id
		WHERE
			c.deleted_at IS NULL
	`

	if req.Name != "" {
		query += ` AND c.name ILIKE ?`
		args = append(args, "%"+req.Name+"%")
	}

	if req.ServiceId != "" {
		query += ` AND c.service_id = ?`
		args = append(args, req.ServiceId)
	}

	sortByMap := map[string]string{
		"name":       "c.name",
		"created_at": "c.created_at",
	}

	sortTypeMap := map[string]string{
		"asc":  "ASC",
		"desc": "DESC",
	}

	query += ` ORDER BY ` + sortByMap[req.SortBy] + ` ` + sortTypeMap[req.SortType]

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetCommercials - Failed to query")
		return res, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.CommercialItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}
