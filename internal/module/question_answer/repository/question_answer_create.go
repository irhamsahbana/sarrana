package repository

import (
	"codebase-app/internal/module/question_answer/entity"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"strings"

	"github.com/oklog/ulid/v2"
	"github.com/pgvector/pgvector-go"
	"github.com/rs/zerolog/log"
)

func (r *qaRepo) CreateAnswer(ctx context.Context, req *entity.CreateAnswerRequest) (entity.CreateAnswerResponse, error) {
	var (
		res   = entity.CreateAnswerResponse{}
		query strings.Builder
		args  = make(map[string]any)
		err   error
	)

	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateAnswer failed to start transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			err := tx.Rollback()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::CreateAnswer failed to rollback transaction")
			}
			return
		}
		err := tx.Commit()
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateAnswer failed to commit transaction")
		}
	}()
	var lockres int
	query.WriteString("SELECT 1 FROM question_answers WHERE id = $1 AND deleted_at IS NULL FOR UPDATE")
	err = tx.GetContext(ctx, &lockres, query.String(), req.QuestionId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repo::CreateAnswer question not found")
			return res, errmsg.NewHttpErrors(404).Message("Question not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateAnswer failed to lock question_answers")
		return res, err
	}

	query.Reset()
	query.WriteString(`
		INSERT INTO
			question_answers (
				id,
				parent_id,
				user_id,
				message,
				entity_id,
				entity_type
			)
		SELECT
			:id,
			:parent_id,
			:user_id,
			:message,
			qa.entity_id,
			qa.entity_type
		FROM
			question_answers qa
		WHERE
			qa.id = :parent_id
	`)
	id := ulid.Make().String()
	args["id"] = id
	args["parent_id"] = req.QuestionId
	args["user_id"] = req.UserId
	args["message"] = req.Message

	_, err = tx.NamedExecContext(ctx, query.String(), args)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateAnswer failed to insert answer")
		return res, err
	}

	query.Reset()
	query.WriteString(`
		UPDATE
			question_answers
		SET
			answer_counter = answer_counter + 1
		WHERE
			id = $1
	`)
	_, err = tx.ExecContext(ctx, query.String(), req.QuestionId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateAnswer failed to update answer_counter")
		return res, err
	}

	res.Id = id
	res.QuestionsId = req.QuestionId
	res.UserId = req.UserId
	res.Message = req.Message

	return res, nil
}

func (r *qaRepo) QnaAnalytics(ctx context.Context, req *entity.QnaAnalyticsReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::QnaAnalytics - failed to begin transaction")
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
				AND action = 'qna'
			FOR UPDATE
		)
	`
	err = r.db.GetContext(ctx, &exists, r.db.Rebind(queryCheck), req.ListingId, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::QnaAnalytics - failed to query")
		return err
	}

	// if message already exists, skip the process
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
			'qna',
			0.8,
			(SELECT id FROM businesses WHERE user_id = ?)
		)
	`
	args = append(args, ulid.Make().String(), req.ListingId, req.UserId)

	_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::QnaAnalytics - failed to query")
		return err
	}

	// add message count to listing
	query = `
		SELECT 1 FROM business_listings WHERE id = ? FOR UPDATE
	`
	_, err = tx.ExecContext(ctx, tx.Rebind(query), req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::QnaAnalytics - failed to query")
		return err
	}

	query = `
		UPDATE business_listings
		SET
			comment_counter = comment_counter + 1
		WHERE id = ?
		AND deleted_at IS NULL
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query), req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::QnaAnalytics - failed to query")
		return err
	}

	// lock business preferences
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
		log.Error().Err(err).Any("payload", req).Msg("repo::QnaAnalytics - failed to query")
		return err
	}

	var listingEmbedding pgvector.Vector
	query = `
		SELECT
			embedding
		FROM
			business_listings
		WHERE
			id = ?
	`
	err = tx.GetContext(ctx, &listingEmbedding, tx.Rebind(query), req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::QnaAnalytics - failed to query")
		return err
	}

	// recalculate business preference and update
	newBusinessVector, err := pkg.CalculateNewVector(businessEmbedding.Slice(), listingEmbedding.Slice(), 0.8)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::QnaAnalytics - failed to calculate new vector")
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
		log.Error().Err(err).Any("payload", req).Msg("repo::QnaAnalytics - failed to query")
		return err
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::QnaAnalytics - failed to commit transaction")
		return err
	}

	return nil
}
