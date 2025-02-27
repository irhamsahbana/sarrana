package repository

import (
	"codebase-app/internal/module/question_answer/entity"
	"context"
	"strings"

	"github.com/rs/zerolog/log"
)

func (r *qaRepo) GetQuestions(ctx context.Context, req *entity.GetQuestionsRequest) (entity.GetQuestionsResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.GetQuestionsItem
	}

	var (
		res   = entity.GetQuestionsResponse{}
		query = strings.Builder{}
		data  = make([]dao, 0, req.Paginate)
		arg   = make([]any, 0, 4)
	)
	res.Items = make([]entity.GetQuestionsItem, 0)

	query.WriteString(`
		SELECT
			COUNT(*) OVER() AS total_data,
			qa.id,
			qa.user_id,
			-- u.first_name,
			-- u.last_name,
			CASE
				WHEN b.license_url IS NOT NULL THEN b.name
				ELSE u.username
			END AS first_name,
			-- ud.profile_picture_url,
			b.image_url AS profile_picture_url,
			qa.message,
			qa.answer_counter,
			qa.created_at,
			qa.updated_at
		FROM
			question_answers qa
		LEFT JOIN users u ON u.id = qa.user_id
		-- LEFT JOIN user_details ud ON ud.user_id = u.id
		LEFT JOIN businesses b ON b.user_id = u.id
		WHERE
			qa.deleted_at IS NULL
			AND qa.parent_id IS NULL
	`)

	if req.EntityId != "" {
		query.WriteString(" AND qa.entity_id = ?")
		arg = append(arg, req.EntityId)
	}

	if req.EntityType != "" {
		query.WriteString(" AND qa.entity_type = ?")
		arg = append(arg, req.EntityType)
	}

	orderByMap := map[string]string{
		"oldest": " ORDER BY qa.id ASC",
		"latest": " ORDER BY qa.id DESC",
	}

	if req.OrderBy != "" {
		query.WriteString(orderByMap[req.OrderBy])
	}

	query.WriteString(" LIMIT ? OFFSET ?")
	arg = append(arg, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx,
		&data,
		r.db.Rebind(query.String()),
		arg...,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestions failed to get questions")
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
			id = ?
	`

	queryEntityTypeCommercialListings := `
		SELECT
			user_id
		FROM
			commercials
		WHERE
			id = (SELECT commercial_id FROM commercial_listings WHERE id = ?)
	`

	queryEntityTypeBusinessListings := `
		SELECT
			user_id
		FROM
			businesses
		WHERE
			id = (SELECT business_id FROM business_listings WHERE id = ?)
	`

	if len(data) > 0 {
		if req.EntityType == "crowners" {
			err := r.db.GetContext(ctx, &AuthorUserId, r.db.Rebind(queryEntityTypeCrowners), req.EntityId)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestions failed to get questions")
			}
		}
		if req.EntityType == "commercial_listings" {
			err := r.db.GetContext(ctx, &AuthorUserId, r.db.Rebind(queryEntityTypeCommercialListings), req.EntityId)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestions failed to get questions")
			}
		}
		if req.EntityType == "business_listings" {
			err := r.db.GetContext(ctx, &AuthorUserId, r.db.Rebind(queryEntityTypeBusinessListings), req.EntityId)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestions failed to get questions")
			}
		}

		res.Meta.TotalData = data[0].TotalData
	}

	for _, d := range data {
		d.IsAuthor = d.UserId == AuthorUserId

		res.Items = append(res.Items, d.GetQuestionsItem)
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)
	return res, nil
}
