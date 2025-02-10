package repository

import (
	"codebase-app/internal/module/message/entity"
	"context"
	"strings"

	"github.com/rs/zerolog/log"
)

func (r *msgRepository) GetDirectConversations(ctx context.Context, req *entity.DirectConversationsReq) (entity.DirectConversationsResp, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.Conversation
	}

	var (
		query strings.Builder
		args  = make([]any, 0, 3)
		res   entity.DirectConversationsResp
		data  = make([]dao, 0)
	)
	res.Data = make([]*entity.Conversation, 0)

	query.WriteString(`
		WITH is_member AS (
			SELECT 1 FROM direct_conversations dc
			WHERE
				dc.id = ?
				AND (
					dc.first_party_id = (SELECT id FROM businesses WHERE user_id = ?)
					OR dc.second_party_id = (SELECT id FROM businesses WHERE user_id = ?)
				)
		)
		SELECT
			COUNT(*) OVER() AS total_data,
			m.id,
			m.sender_id AS user_id,
			CASE
				WHEN u.username IS NOT NULL THEN u.username
				ELSE b.name
			END AS name,
			b.image_url,
			m.message,
			m.created_at
		FROM
			direct_conversation_messages m
		JOIN
			businesses b ON b.id = m.sender_id
		JOIN
			users u ON u.id = b.user_id
		WHERE
			m.conversation_id = ?
			AND EXISTS (SELECT 1 FROM is_member)
		ORDER BY
			m.created_at DESC
		LIMIT ? OFFSET ?
	`)
	args = append(args,
		req.ConversationId, req.UserId, req.UserId,
		req.ConversationId,
		req.Paginate, (req.Page-1)*req.Paginate,
	)
	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query.String()), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetDirectMessages - Failed to query")
		return res, err
	}

	// reverse the order of the messages
	for i, j := 0, len(data)-1; i < j; i, j = i+1, j-1 {
		data[i], data[j] = data[j], data[i]
	}

	for _, d := range data {
		res.Data = append(res.Data, &d.Conversation)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)
	return res, nil
}
