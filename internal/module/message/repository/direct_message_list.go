package repository

import (
	"codebase-app/internal/module/message/entity"
	"context"
	"strings"

	"github.com/rs/zerolog/log"
)

func (r *msgRepository) GetDirectMessages(ctx context.Context, req *entity.DirectMessagesReq) (entity.DirectMessagesResp, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.DirectMessage
	}

	var (
		query strings.Builder
		args  = make([]any, 0, 3)
		res   entity.DirectMessagesResp
		data  = make([]dao, 0)
	)
	res.Data = make([]*entity.DirectMessage, 0)

	query.WriteString(`
		WITH user_business AS (
			SELECT id FROM businesses WHERE user_id = ?
		)
		SELECT
			COUNT(*) OVER() AS total_data,
			dc.id,
			CASE
				WHEN dc.first_party_id = (SELECT id FROM user_business) THEN dc.second_party_id
				ELSE dc.first_party_id
			END AS business_id,
			CASE
				WHEN u.username IS NOT NULL THEN u.username
				ELSE b.name
			END AS name,
			b.image_url,
			ur.unread_count,
			lm.message AS last_message,
			lm.created_at AS last_message_created_at
		FROM
			direct_conversations dc
		JOIN
			direct_conversation_unread_messages ur ON (
				ur.conversation_id = dc.id AND ur.business_id = (SELECT id FROM user_business)
			)
		JOIN
			businesses b ON b.id = (
				CASE
					WHEN dc.first_party_id = (SELECT id FROM user_business) THEN dc.second_party_id
					ELSE dc.first_party_id
				END
			)
		JOIN
			users u ON u.id = b.user_id
		JOIN LATERAL (
			SELECT
				m.message,
				m.created_at
			FROM direct_conversation_messages m
			WHERE m.conversation_id = dc.id
			ORDER BY m.created_at DESC
			LIMIT 1
		) lm ON TRUE
		WHERE
			(
				dc.first_party_id = (SELECT id FROM user_business)
				OR dc.second_party_id = (SELECT id FROM user_business)
			)
		ORDER BY lm.created_at DESC
		LIMIT ? OFFSET ?
	`)

	args = append(args, req.UserId, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query.String()), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetDirectMessages - Failed to query")
		return res, err
	}

	for _, d := range data {
		res.Meta.TotalData = d.TotalData
		res.Data = append(res.Data, &d.DirectMessage)
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}
