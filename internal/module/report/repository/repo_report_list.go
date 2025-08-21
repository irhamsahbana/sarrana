package repository

import (
	"codebase-app/internal/module/report/entity"
	"context"
	"strings"

	"github.com/rs/zerolog/log"
)

func (r *reportRepository) GetReports(ctx context.Context, req *entity.GetReportsRequest) (entity.GetReportsResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.GetReportsResponseItem
	}
	var (
		res   = entity.GetReportsResponse{}
		query = strings.Builder{}
		arg   = make([]any, 0, 3)
		data  = make([]dao, 0)
	)
	res.Items = make([]entity.GetReportsResponseItem, 0)

	query.WriteString(`
		SELECT
			COUNT(*) OVER() AS total_data,
			r.id,
			r.user_id,
			u.first_name,
			u.last_name,
			u.email,
			r.entity_type,
			r.is_action_taken,
			r.message,
			r.created_at,
			r.updated_at
		FROM reports r
		LEFT JOIN users u ON r.user_id = u.id
		WHERE
			1 = 1
	`)

	if req.EntityType != "" {
		query.WriteString(` AND r.entity_type = ?`)
		arg = append(arg, req.EntityType)
	}

	if req.IsActionTaken != "" {
		query.WriteString(` AND r.is_action_taken = ?`)
		arg = append(arg, req.IsActionTaken)
	}

	orderByMap := map[string]string{
		"oldest": "r.created_at ASC",
		"latest": "r.created_at DESC",
	}

	if orderBy, ok := orderByMap[req.OrderBy]; ok {
		query.WriteString(` ORDER BY ` + orderBy)
	} else {
		query.WriteString(` ORDER BY r.created_at DESC`)
	}

	query.WriteString(` LIMIT ? OFFSET ?`)
	arg = append(arg, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query.String()), arg...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetReports - failed to get reports")
		return res, err
	}

	for _, item := range data {
		item.EntityTypeFormatted = strings.ReplaceAll(item.EntityType, "_", " ")
		res.Items = append(res.Items, item.GetReportsResponseItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)
	return res, nil
}
