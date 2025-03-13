package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/message/entity"
	"codebase-app/internal/module/message/ports"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/pgvector/pgvector-go"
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

func (r *msgRepository) UnreadDirectMessageCounters(ctx context.Context, req *entity.UnreadDirectMessageCountersReq) (entity.UnreadDirectMessageCountersResp, error) {
	var (
		query = `
			WITH business AS (
				SELECT id FROM businesses WHERE user_id = ?
			)
			SELECT
				COUNT(*) AS unread_count
			FROM
				direct_conversation_unread_messages
			WHERE
				business_id = (SELECT id FROM business)
				AND unread_count > 0
		`
		resp entity.UnreadDirectMessageCountersResp
		args = []interface{}{req.UserId}
	)

	err := r.db.GetContext(ctx, &resp.UnreadCount, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UnreadDirectMessageCounters - Failed to query")
		return resp, err
	}

	return resp, nil
}

func (r *msgRepository) MessageAnalytics(ctx context.Context, req *entity.MessageAnalyticsReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::MessageAnalytics - failed to begin transaction")
		return err
	}
	defer tx.Rollback()

	var exists bool
	queryCheck := `
		SELECT EXISTS (
			SELECT 1 FROM business_history_logs
			WHERE
				listing_id = ?
				AND business_id = (SELECT id FROM businesses WHERE user_id = ?)
				AND action = 'message'
			FOR UPDATE
		)
	`
	err = r.db.GetContext(ctx, &exists, r.db.Rebind(queryCheck), req.ListingId, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::MessageAnalytics - failed to query")
		return err
	}

	// if message already exists, return
	if exists {
		return nil
	}

	var args = make([]any, 0)
	query := `
		INSERT INTO business_history_logs (
			id,
			listing_id,
			action,
			weight,
			business_id
		) VALUES (
			?,
			?,
			'message',
			1.0,
			(SELECT id FROM businesses WHERE user_id = ?)
		)
	`
	args = append(args, ulid.Make().String(), req.ListingId, req.UserId)

	_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::MessageAnalytics - failed to query")
		return err
	}

	// add message count to listing
	query = `
		SELECT 1 FROM business_listings WHERE id = ? FOR UPDATE
	`
	_, err = tx.ExecContext(ctx, tx.Rebind(query), req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::MessageAnalytics - failed to query")
		return err
	}

	query = `
		UPDATE business_listings
		SET
			message_counter = message_counter + 1
		WHERE
			id = ?
			AND deleted_at IS NULL
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query), req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::MessageAnalytics - failed to query")
		return err
	}

	// recalculate business preference

	// lock the row
	var businessEmbedding pgvector.Vector
	query = `
		SELECT
			embedding
		FROM
			business_preferences
		WHERE
			business_id = (SELECT id FROM businesses WHERE user_id = ?)
		FOR UPDATE
	`
	err = tx.GetContext(ctx, &businessEmbedding, tx.Rebind(query), req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::MessageAnalytics - failed to query")
		return err
	}

	var listingEmbedding pgvector.Vector
	query = `
		SELECT
			embedding
		FROM
			business_listings
		WHERE id = ?
	`
	err = tx.GetContext(ctx, &listingEmbedding, tx.Rebind(query), req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::MessageAnalytics - failed to query")
		return err
	}

	newBusinessVector, err := pkg.CalculateNewVector(businessEmbedding.Slice(), listingEmbedding.Slice(), 1.0)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::MessageAnalytics - failed to calculate new vector")
		return err
	}

	query = `
		UPDATE business_preferences
		SET
			embedding = ?
		WHERE
			business_id = (SELECT id FROM businesses WHERE user_id = ?)
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query),
		pgvector.NewVector(newBusinessVector),
		req.UserId,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::MessageAnalytics - failed to query")
		return err
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::MessageAnalytics - failed to commit transaction")
		return err
	}

	return nil
}
