package repository

import (
	"codebase-app/internal/module/report/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"strings"

	"github.com/rs/zerolog/log"
)

func (r *reportRepository) GetReport(ctx context.Context, req *entity.GetReportRequest) (entity.GetReportResponse, error) {
	var (
		res = entity.GetReportResponse{}
	)

	query := `
		SELECT
			r.id,
			r.user_id,
			r.entity_id,
			CASE
				WHEN r.entity_type = 'crowners' THEN c.title
				WHEN r.entity_type = 'question_answers' THEN qa.message
				WHEN r.entity_type = 'business_listings' THEN bl.title
				ELSE 'unknown'
			END AS entity_title,
			r.entity_type,
			r.entity_sub_type,
			u.first_name,
			u.last_name,
			u.email,
			ud.profile_picture_url,
			r.message,
			r.is_action_taken,
			r.created_at,
			r.updated_at
		FROM reports r
		LEFT JOIN users u ON r.user_id = u.id
		LEFT JOIN user_details ud ON r.user_id = ud.user_id
		LEFT JOIN crowners c ON r.entity_id = c.id
		LEFT JOIN question_answers qa ON r.entity_id = qa.id
		LEFT JOIN business_listings bl ON r.entity_id = bl.id
		WHERE
			r.id = $1
			AND r.deleted_at IS NULL
	`

	if err := r.db.GetContext(ctx, &res, query, req.Id); err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repo::GetReport - report not found")
			return res, errmsg.NewHttpErrors(404, errmsg.WithMessage("Report not found"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::GetReport - failed to get report")
		return res, err
	}

	res.EntityTypeFormatted = strings.ReplaceAll(res.EntityType, "_", " ")

	return res, nil
}
