package repository

import (
	"codebase-app/internal/infrastructure/config"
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

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateQuestion - failed to begin transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			errRollback := tx.Rollback()
			if errRollback != nil {
				log.Error().Err(errRollback).Any("payload", req).Msg("repo::CreateQuestion - failed to rollback transaction")
			}
			return
		}

		errCommit := tx.Commit()
		if errCommit != nil {
			log.Error().Err(errCommit).Any("payload", req).Msg("repo::CreateQuestion - failed to commit transaction")
		}
	}()

	// checking if entity_id exists in table based on entity_type
	entityExist := false

	queryExist := "SELECT EXISTS(SELECT 1 FROM " + req.EntityType + " WHERE id = $1 AND deleted_at IS NULL)"

	err = tx.GetContext(ctx, &entityExist, queryExist, req.EntityId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateQuestion - failed to check entity_id")
		return res, err
	}

	if !entityExist {
		log.Warn().Any("payload", req).Msg("repo::CreateQuestion - entity_id not found")
		return res, errmsg.NewHttpErrors(404, errmsg.WithErrors("entity_id", "entity_id not found"))
	}

	query := `
		INSERT INTO question_answers (id, entity_id, user_id, message, entity_type)
		VALUES (:id, :entity_id, :user_id, :message, :entity_type)
	`

	_, err = tx.NamedExecContext(ctx, query, res)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateQuestion - failed to insert question")
		return res, err
	}

	// query owner id
	var authorId string
	var link string
	switch req.EntityType {
	case "crowners":
		query = "SELECT user_id FROM crowners WHERE id = ? AND deleted_at IS NULL"
		var lt int
		queryListingType := "SELECT listing_type FROM crowners WHERE id = ? AND deleted_at IS NULL"
		err = tx.GetContext(ctx, &lt, tx.Rebind(queryListingType), req.EntityId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateQuestion - failed to get listing type")
			return res, err
		}

		switch lt {
		case 1:
			link = "{{client_base_url}}" + config.Envs.FrontendURL.CrownerEventDetail + req.EntityId
		case 2:
			link = "{{client_base_url}}" + config.Envs.FrontendURL.CrownerCommunityDetail + req.EntityId
		case 3:
			link = "{{client_base_url}}" + config.Envs.FrontendURL.CrownerTutorDetail + req.EntityId
		}

	case "commercial_listings":
		query = `
			SELECT
				user_id
			FROM
				commercials
			WHERE
				id = (
					SELECT
						commercial_id
					FROM
						commercial_listings WHERE id = ?
						AND deleted_at IS NULL
				)
		`
		link = "{{commercial_base_url}}" + config.Envs.FrontendURL.CommercialListingDetail + req.EntityId

	case "business_listings":
		query = `
			SELECT
				user_id
			FROM
				businesses
			WHERE
				id = (
					SELECT
						business_id
					FROM
						business_listings WHERE id = ?
						AND deleted_at IS NULL
				)
		`
		link = "{{businesses_base_url}}" + config.Envs.FrontendURL.BusinessListingDetail + req.EntityId

	}

	err = tx.GetContext(ctx, &authorId, tx.Rebind(query), req.EntityId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateQuestion - failed to get author id")
		return res, err
	}

	// create notification
	if authorId == req.UserId {
		return res, nil
	}

	query = `
		INSERT INTO notifications (id, notifier_user_id, notified_user_id, entity_id, entity_type, title, message, link)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query),
		ulid.Make().String(),
		req.UserId,
		authorId,
		req.EntityId,
		req.EntityType,
		"New Question",
		"commented on your listing",
		link,
	)

	return res, nil
}
