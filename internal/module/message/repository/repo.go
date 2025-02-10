package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/message/entity"
	"codebase-app/internal/module/message/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

var _ ports.MessageRepository = &msgRepository{}

type msgRepository struct {
	db *sqlx.DB
}

func NewMessageRepository() *msgRepository {
	return &msgRepository{
		db: adapter.Adapters.CrownersPostgres,
	}
}

func (r *msgRepository) GetMessages(ctx context.Context, req *entity.MessagesRequest) (entity.MessagesResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.Message
	}

	var (
		query strings.Builder
		args  = make([]any, 0, 3)
		res   entity.MessagesResponse
		data  = make([]dao, 0)
	)
	res.Items = make([]entity.Message, 0)

	isMember, err := r.IsUserMember(ctx, req.CrownerId, req.UserId)
	if err != nil {
		return res, err
	}

	if !isMember {
		return res, errmsg.NewHttpErrors(403, errmsg.WithMessage("You are not a member of this group"))
	}

	query.WriteString(`
		SELECT
			COUNT(*) OVER() AS total_data,
			u.first_name,
			u.last_name,
			ud.profile_picture_url,
			m.message,
			m.created_at
		FROM
			group_messages m
		LEFT JOIN
			users u ON u.id = m.sender_user_id
		LEFT JOIN
			user_details ud ON ud.user_id = u.id
		WHERE
			m.crowner_id = ?
		ORDER BY
			m.created_at DESC
		LIMIT ? OFFSET ?
	`)
	args = append(args, req.CrownerId, req.Paginate, (req.Page-1)*req.Paginate)

	err = r.db.SelectContext(ctx, &data, r.db.Rebind(query.String()), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetMessages - Failed to query")
		return res, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.Message)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	// reverse the order of the messages
	for i, j := 0, len(res.Items)-1; i < j; i, j = i+1, j-1 {
		res.Items[i], res.Items[j] = res.Items[j], res.Items[i]
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)
	return res, nil
}

func (r *msgRepository) IsUserMember(ctx context.Context, crownerId, userId string) (bool, error) {
	var (
		query = `
			SELECT
				CASE
				WHEN EXISTS (SELECT 1 FROM crowners_users_interests ci WHERE ci.crowner_id = ? AND ci.user_id = ?) THEN TRUE
				WHEN EXISTS (SELECT 1 FROM crowners_event_rsvps cr WHERE cr.crowner_id = ? AND cr.user_id = ?) THEN TRUE
				ELSE FALSE
			END AS is_member
		`
		isMember bool
		args     = []interface{}{crownerId, userId, crownerId, userId}
	)

	err := r.db.GetContext(ctx, &isMember, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("crowner_id", crownerId).Any("user_id", userId).Msg("repo::IsUserMember - Failed to query")
		return false, err
	}

	return isMember, nil
}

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
		LEFT JOIN LATERAL (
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

func (r *msgRepository) GetDirectMessage(ctx context.Context, req *entity.DirectMessageDetailReq) (entity.DirectMessageDetailResp, error) {
	var (
		query = `
			WITH user_business AS (
				SELECT id FROM businesses WHERE user_id = ?
			)
			SELECT
				dc.id,
				(SELECT id FROM user_business) AS logged_in_business_id,
				CASE
					WHEN dc.first_party_id = (SELECT id FROM user_business) THEN dc.second_party_id
					ELSE dc.first_party_id
				END AS chat_partner_business_id,
				(
					CASE
						WHEN dc.first_party_id = (SELECT id FROM user_business)
							THEN CASE WHEN u2.username IS NOT NULL THEN u2.username ELSE b2.name END
						ELSE CASE WHEN u1.username IS NOT NULL THEN u1.username ELSE b1.name END
					END
				) AS chat_partner_business_name,
				(
					CASE
						WHEN dc.first_party_id = (SELECT id FROM user_business) THEN b2.image_url
						ELSE b1.image_url
					END
				) AS chat_partner_business_image_url
			FROM
				direct_conversations dc
			JOIN
				businesses b1 ON b1.id = dc.first_party_id
			JOIN
				businesses b2 ON b2.id = dc.second_party_id
			JOIN
				users u1 ON u1.id = b1.user_id
			JOIN
				users u2 ON u2.id = b2.user_id
			WHERE
				dc.id = ?
				AND (
					dc.first_party_id = (SELECT id FROM businesses WHERE user_id = ?)
					OR dc.second_party_id = (SELECT id FROM businesses WHERE user_id = ?)
				)
		`
		resp entity.DirectMessageDetailResp
		args = []interface{}{req.UserId, req.ConversationId, req.UserId, req.UserId}
	)

	err := r.db.GetContext(ctx, &resp, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetDirectMessage - Failed to query")
		return resp, err
	}

	return resp, nil
}
