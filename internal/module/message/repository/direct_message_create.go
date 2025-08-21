package repository

import (
	"codebase-app/internal/module/message/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *msgRepository) CreateDirectMessage(ctx context.Context, req *entity.CreateDirectMessageReq) (entity.CreateDirectMessageResp, error) {
	var (
		res    entity.CreateDirectMessageResp
		userId string
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateDirectMessage - Failed to begin transaction")
		return res, err
	}
	defer tx.Rollback()

	// check if the recipient is creator themselves
	queryBusiness := `SELECT user_id FROM businesses WHERE id = ?`
	err = tx.GetContext(ctx, &userId, r.db.Rebind(queryBusiness), req.RecipientId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repo::CreateDirectMessage - Business not found")
			return res, errmsg.NewHttpErrors(404).Message("Recipient not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateDirectMessage - Failed to query business")
		return res, err
	}

	if userId == req.UserId {
		log.Warn().Any("payload", req).Msg("repo::CreateDirectMessage - Cannot send message to yourself")
		return res, errmsg.NewHttpErrors(400).Message("Cannot send message to yourself")
	}

	// check if the conversation already exists
	query := `
		WITH first_party AS (
			SELECT id FROM businesses WHERE user_id = ? AND deleted_at IS NULL
		),
		second_party AS (
			SELECT ? AS id
		)
		SELECT
			id
		FROM
			direct_conversations dm
		WHERE
			(
				first_party_id = (SELECT id FROM first_party)
				AND second_party_id = (SELECT id FROM second_party)
			)
			OR
			(
				first_party_id = (SELECT id FROM second_party)
				AND second_party_id = (SELECT id FROM first_party)
			)
	`

	err = tx.GetContext(ctx, &res.Id, tx.Rebind(query),
		req.UserId, req.RecipientId,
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

	// create a new conversation
	query = `
		INSERT INTO direct_conversations (id, first_party_id, second_party_id)
		VALUES (?, (SELECT id from businesses WHERE user_id = ? AND deleted_at IS NULL), ?)
	`

	_, err = tx.ExecContext(ctx, r.db.Rebind(query), res.Id, req.UserId, req.RecipientId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateDirectMessage - Failed to insert")
		return res, err
	}

	// create unread messages for the recipient and the sender
	query = `
		INSERT INTO direct_conversation_unread_messages (id, conversation_id, business_id, unread_count)
		VALUES
			(?, ?, (SELECT id FROM businesses WHERE user_id = ?), 0),
			(?, ?, ?, 0)
	`

	_, err = tx.ExecContext(ctx, r.db.Rebind(query),
		ulid.Make().String(), res.Id, req.UserId,
		ulid.Make().String(), res.Id, req.RecipientId,
	)

	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateDirectMessage - Failed to insert unread messages")
		return res, err
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateDirectMessage - Failed to commit transaction")
		return res, err
	}

	return res, nil
}
