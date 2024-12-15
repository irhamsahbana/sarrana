package repository

import (
	"codebase-app/internal/module/question_answer/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *qaRepo) CreateQuestion(ctx context.Context, req *entity.CreateQuestionRequest) (entity.CreateQuestionResponse, error) {
	var (
		res = entity.CreateQuestionResponse{
			Id:         ulid.Make().String(),
			EntityId:   req.EntityId,
			UserId:     req.UserId,
			Message:    req.Message,
			EntityType: req.EntityType,
		}
	)

	// checking if entity_id exists in table based on entity_type
	entityExist := false

	queryExist := "SELECT EXISTS(SELECT 1 FROM " + req.EntityType + " WHERE id = $1)"

	err := r.db.GetContext(ctx, &entityExist, queryExist, req.EntityId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::qaRepository-CreateQuestion failed to check entity_id")
		return res, err
	}

	if !entityExist {
		log.Warn().Any("payload", req).Msg("repo::qaRepository-CreateQuestion entity_id not found")
		return res, errmsg.NewHttpErrors(404, errmsg.WithErrors("entity_id", "entity_id not found."))
	}

	query := `
		INSERT INTO question_answers (id, entity_id, user_id, message, entity_type)
		VALUES (:id, :entity_id, :user_id, :message, :entity_type)
	`

	_, err = r.db.NamedExecContext(ctx, query, res)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::qaRepository-CreateQuestion failed to insert question")
		return res, err
	}

	return res, nil
}
