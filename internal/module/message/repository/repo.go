package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/message/entity"
	"codebase-app/internal/module/message/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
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

func (r *msgRepository) CreateDirectMessage(ctx context.Context, req *entity.CreateDirectMessageReq) (entity.CreateDirectMessageResp, error) {
	var (
		res entity.CreateDirectMessageResp
	)

	query := `
		SELECT
			id
		FROM
			direct_messages dm
		WHERE
			(user_1_id = ? AND user_2_id = ?)
		OR
			(user_1_id = ? AND user_2_id = ?)
	`

	err := r.db.GetContext(ctx, &res.Id, r.db.Rebind(query),
		req.UserId, req.RecipientId,
		req.RecipientId, req.UserId,
	)
	if err != nil && err != sql.ErrNoRows {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateDirectMessage - Failed to query")
		return res, err
	}

	// if the conversation already exists, return the id
	if res.Id != "" {
		return res, nil
	} else {
		res.Id = ulid.Make().String()
	}

	// QUESTION: user_id or business_id?
	query = `
		INSERT INTO direct_conversations (id, user_1_id, user_2_id)
		VALUES (?, ?, ?)
	`

	_, err = r.db.ExecContext(ctx, r.db.Rebind(query), res.Id, req.UserId, req.RecipientId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateDirectMessage - Failed to insert")
		return res, err
	}

	return res, nil
}
