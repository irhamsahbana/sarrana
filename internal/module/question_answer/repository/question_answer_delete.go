package repository

import (
	"codebase-app/internal/module/question_answer/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"time"

	"github.com/rs/zerolog/log"
)

func (r *qaRepo) DeleteQuestionAnswer(ctx context.Context, req *entity.DeleteQuestionAnswerRequest) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeleteQuestionAnswer failed to start transaction")
		return err
	}
	defer func() {
		if err != nil {
			err := tx.Rollback()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::DeleteQuestionAnswer failed to rollback transaction")
			}
			return
		}
		err := tx.Commit()
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::DeleteQuestionAnswer failed to commit transaction")
		}
	}()
	type qna struct {
		Id        string     `db:"id"`
		ParentId  *string    `db:"parent_id"`
		ACounter  int        `db:"answer_counter"`
		DeletedAt *time.Time `db:"deleted_at"`
	}

	var (
		args = make([]any, 0)
	)

	query := `
		UPDATE
			question_answers
		SET
			deleted_at = NOW()
		WHERE
			id = ?
			AND deleted_at IS NULL
	`
	args = append(args, req.Id)

	if req.Role != "superadmin" && req.Role != "admin" {
		query += ` AND user_id = ?`
		args = append(args, req.UserId)
	}

	query += `
		RETURNING
			id, parent_id, answer_counter, deleted_at
	`

	var qnaData qna
	err = tx.GetContext(ctx, &qnaData, tx.Rebind(query), args...)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repo::DeleteQuestionAnswer question_answer not found")
			return errmsg.NewHttpErrors(404, errmsg.WithMessage("Question/Answer not found"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::DeleteQuestionAnswer failed to delete question_answer")
		return err
	}

	if qnaData.ParentId != nil && qnaData.DeletedAt != nil {
		queryLock := "SELECT 1 FROM question_answers WHERE id = $1 FOR UPDATE"
		_, err = tx.ExecContext(ctx, queryLock, *qnaData.ParentId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::DeleteQuestionAnswer failed to lock row")
			return err
		}

		queryUpdate := `
			UPDATE
				question_answers
			SET
				answer_counter = answer_counter - 1
			WHERE
				id = $1
		`

		_, err = tx.ExecContext(ctx, queryUpdate, *qnaData.ParentId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::DeleteQuestionAnswer failed to update answer_counter")
			return err
		}
	}

	return nil
}
