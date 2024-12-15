package repository

import (
	"codebase-app/internal/module/question_answer/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"strings"

	"github.com/oklog/ulid/v2"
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
