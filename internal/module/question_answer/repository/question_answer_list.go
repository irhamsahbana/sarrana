package repository

import (
	"codebase-app/internal/module/question_answer/entity"
	"context"
	"strings"

	"github.com/rs/zerolog/log"
)

func (r *qaRepo) GetQuestionAnswers(ctx context.Context, req *entity.GetQuestionAnswersRequest) (entity.GetQuestionAnswersResponse, error) {
	type dao struct {
		TotalData  int    `db:"total_data"`
		EntityType string `db:"entity_type"`
		entity.GetQuestionAnswersItem
	}

	var (
		res   = entity.GetQuestionAnswersResponse{}
		query = strings.Builder{}
		data  = make([]dao, 0, req.Paginate)
		arg   = make([]any, 0, 3)
	)
	res.Items = make([]entity.GetQuestionAnswersItem, 0)

	query.WriteString(`
		SELECT
			COUNT(*) OVER() AS total_data,
			qa.id,
			qa.user_id,
			qa.entity_type,
			-- u.first_name,
			-- u.last_name,
			CASE
				WHEN b.license_url IS NOT NULL THEN b.name
				ELSE u.username
			END AS first_name,
			-- ud.profile_picture_url,
			b.image_url AS profile_picture_url,
			qa.message,
			qa.created_at,
			qa.updated_at
		FROM
			question_answers qa
		LEFT JOIN users u ON u.id = qa.user_id
		-- LEFT JOIN user_details ud ON ud.user_id = u.id
		LEFT JOIN businesses b ON b.user_id = u.id
		WHERE
			qa.deleted_at IS NULL
			AND qa.parent_id = ?
		ORDER BY qa.id ASC
		LIMIT ? OFFSET ?
	`)
	arg = append(arg, req.QuestionId, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx,
		&data,
		r.db.Rebind(query.String()),
		arg...,
	)

	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestionAnswers failed to get question answers")
		return res, err
	}

	// get is_author
	var AuthorUserId string

	queryEntityTypeCrowners := `
		SELECT
			user_id
		FROM
			crowners
		WHERE
			id = (
				SELECT
					entity_id
				FROM
					question_answers
				WHERE id = ?
			)
	`

	queryEntityTypeCommercialListings := `
		SELECT
			user_id
		FROM
			commercials
		WHERE
			id = (
				SELECT
					commercial_id
				FROM
					commercial_listings WHERE id = (
						SELECT
							entity_id
						FROM
							question_answers WHERE id = ?
					)
			)
	`

	if len(data) > 0 {
		entityType := data[0].EntityType

		switch entityType {
		case "crowners":
			err := r.db.GetContext(ctx, &AuthorUserId, r.db.Rebind(queryEntityTypeCrowners), req.QuestionId)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestionAnswers failed to get is_author")
			}
		case "commercial_listings":
			err := r.db.GetContext(ctx, &AuthorUserId, r.db.Rebind(queryEntityTypeCommercialListings), req.QuestionId)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestionAnswers failed to get is_author")
			}
		}

		res.Meta.TotalData = data[0].TotalData
	}

	for _, d := range data {
		d.GetQuestionAnswersItem.IsAuthor = AuthorUserId == d.GetQuestionAnswersItem.UserId

		res.Items = append(res.Items, d.GetQuestionAnswersItem)
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)
	return res, nil
}
