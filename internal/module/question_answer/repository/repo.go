package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/question_answer/entity"
	"codebase-app/internal/module/question_answer/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

var _ ports.QARepository = &qaRepository{}

type qaRepository struct {
	db *sqlx.DB
}

func NewQARepository() *qaRepository {
	return &qaRepository{
		db: adapter.Adapters.CrownersPostgres,
	}
}

func (r *qaRepository) CreateQuestion(ctx context.Context, req *entity.CreateQuestionRequest) (entity.CreateQuestionResponse, error) {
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

func (r *qaRepository) GetQuestions(ctx context.Context, req *entity.GetQuestionsRequest) (entity.GetQuestionsResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.GetQuestionsItem
	}

	var (
		res   = entity.GetQuestionsResponse{}
		query = strings.Builder{}
		data  = make([]dao, 0, req.Paginate)
		arg   = make([]any, 0, 4)
	)
	res.Items = make([]entity.GetQuestionsItem, 0)

	query.WriteString(`
		SELECT
			COUNT(*) OVER() AS total_data,
			qa.id,
			qa.user_id,
			u.first_name,
			u.last_name,
			ud.profile_picture_url,
			qa.message,
			qa.answer_counter,
			qa.created_at,
			qa.updated_at
		FROM
			question_answers qa
		LEFT JOIN users u ON u.id = qa.user_id
		LEFT JOIN user_details ud ON ud.user_id = u.id
		WHERE
			qa.deleted_at IS NULL
			AND qa.parent_id IS NULL
	`)

	if req.EntityId != "" {
		query.WriteString(" AND qa.entity_id = ?")
		arg = append(arg, req.EntityId)
	}

	if req.EntityType != "" {
		query.WriteString(" AND qa.entity_type = ?")
		arg = append(arg, req.EntityType)
	}

	orderByMap := map[string]string{
		"oldest": " ORDER BY qa.id ASC",
		"latest": " ORDER BY qa.id DESC",
	}

	if req.OrderBy != "" {
		query.WriteString(orderByMap[req.OrderBy])
	}

	query.WriteString(" LIMIT ? OFFSET ?")
	arg = append(arg, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx,
		&data,
		r.db.Rebind(query.String()),
		arg...,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestions failed to get questions")
		return res, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.GetQuestionsItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)
	return res, nil
}

func (r *qaRepository) CreateAnswer(ctx context.Context, req *entity.CreateAnswerRequest) (entity.CreateAnswerResponse, error) {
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

	query.WriteString("SELECT 1 FROM question_answers WHERE id = $1 FOR UPDATE")
	_, err = tx.ExecContext(ctx, query.String(), req.QuestionId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateAnswer failed to lock row")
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

func (r *qaRepository) IsQuestionExist(ctx context.Context, questionId string) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM question_answers WHERE id = $1 AND parent_id IS NULL AND deleted_at IS NULL)"

	var exist bool
	err := r.db.GetContext(ctx, &exist, query, questionId)
	if err != nil {
		log.Error().Err(err).Any("question_id", questionId).Msg("repo::IsQuestionExist failed to check question_id")
		return exist, err
	}

	return exist, nil
}

func (r *qaRepository) GetQuestionAnswers(ctx context.Context, req *entity.GetQuestionAnswersRequest) (entity.GetQuestionAnswersResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.GetQuestionAnswersItem
	}

	var (
		res   = entity.GetQuestionAnswersResponse{}
		query = strings.Builder{}
		data  = make([]dao, 0, req.Paginate)
		arg   = make([]any, 0, 3)
	)
	res.Items = make([]entity.GetQuestionAnswersItem, 0)

	query.WriteString(`
		SELECT
			COUNT(*) OVER() AS total_data,
			qa.id,
			qa.user_id,
			u.first_name,
			u.last_name,
			ud.profile_picture_url,
			qa.message,
			qa.created_at,
			qa.updated_at
		FROM
			question_answers qa
		LEFT JOIN users u ON u.id = qa.user_id
		LEFT JOIN user_details ud ON ud.user_id = u.id
		WHERE
			qa.deleted_at IS NULL
			AND qa.parent_id = ?
		ORDER BY qa.id ASC
		LIMIT ? OFFSET ?
	`)
	arg = append(arg, req.QuestionId, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx,
		&data,
		r.db.Rebind(query.String()),
		arg...,
	)

	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestionAnswers failed to get question answers")
		return res, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.GetQuestionAnswersItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)
	return res, nil
}

func (r *qaRepository) GetQuestionsAdmin(ctx context.Context, req *entity.GetQuestionsAdminRequest) (entity.GetQuestionsAdminResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.GetQuestionsAdminItem
	}
	var (
		res  = entity.GetQuestionsAdminResponse{}
		data = make([]dao, 0, req.Paginate)
		arg  = make([]any, 0, 3)
	)
	res.Items = make([]entity.GetQuestionsAdminItem, 0)

	query := strings.Builder{}

	query.WriteString(`
		SELECT
			COUNT(*) OVER() AS total_data,
			qa.id,
			qa.user_id,
			u.first_name,
			u.last_name,
			u.email,
			qa.answer_counter,
			qa.entity_type,
			qa.message,
			qa.created_at,
			qa.updated_at
		FROM
			question_answers qa
		LEFT JOIN users u ON u.id = qa.user_id
		WHERE
			qa.deleted_at IS NULL
			AND qa.parent_id IS NULL
	`)

	orderMap := map[string]string{
		"oldest": " ORDER BY qa.id ASC",
		"latest": " ORDER BY qa.id DESC",
	}

	if req.OrderBy != "" {
		query.WriteString(orderMap[req.OrderBy])
	}

	query.WriteString(" LIMIT ? OFFSET ?")
	arg = append(arg, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx,
		&data,
		r.db.Rebind(query.String()),
		arg...,
	)

	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestionsAdmin failed to get questions")
		return res, err
	}

	for _, d := range data {
		d.GetQuestionsAdminItem.EntityTypeFormatted = strings.ReplaceAll(d.GetQuestionsAdminItem.EntityType, "_", " ")
		res.Items = append(res.Items, d.GetQuestionsAdminItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)
	return res, nil
}

func (r *qaRepository) GetQuestionAdmin(ctx context.Context, req *entity.GetQuestionAdminRequest) (entity.GetQuestionAdminResponse, error) {
	var (
		res   = entity.GetQuestionAdminResponse{}
		query = strings.Builder{}
	)

	query.WriteString(`
		SELECT
			qa.id,
			qa.entity_id,
			qa.entity_type,
			qa.message,
			qa.created_at,
			u.id AS user_id,
			u.first_name,
			u.last_name,
			u.email,
			ud.profile_picture_url
		FROM
			question_answers qa
		LEFT JOIN users u ON u.id = qa.user_id
		LEFT JOIN user_details ud ON ud.user_id = u.id
		WHERE
			qa.id = $1
			AND qa.deleted_at IS NULL
			AND qa.parent_id IS NULL
	`)

	err := r.db.GetContext(ctx, &res, query.String(), req.QuestionId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repo::GetQuestionAdmin question_id not found")
			return res, errmsg.NewHttpErrors(404, errmsg.WithMessage("Question not found"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestionAdmin failed to get question")
		return res, err
	}

	res.EntityTypeFormatted = strings.ReplaceAll(res.EntityType, "_", " ")

	if res.EntityType == "crowners" {
		query.Reset()
		query.WriteString(`
			SELECT
				CASE
					WHEN listing_type = 1 THEN 'events'
					WHEN listing_type = 2 THEN 'communities'
					WHEN listing_type = 3 THEN 'community_tutors'
					ELSE 'unknown'
				END AS listing_type,
				CASE
					WHEN listing_type = 1 THEN 'events'
					WHEN listing_type = 2 THEN 'communities'
					WHEN listing_type = 3 THEN 'community tutors'
					ELSE 'unknown'
				END AS listing_type_formatted,
				title
			FROM
				crowners
			WHERE
				id = $1
		`)

		err = r.db.GetContext(ctx, &res, query.String(), res.EntityId)
		if err != nil {
			if err != sql.ErrNoRows {
				log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestionAdmin failed to get crowners data")
				return res, err
			}
		}

	}

	return res, nil
}

func (r *qaRepository) GetQuestionAnswersAdmin(ctx context.Context, req *entity.GetQuestionAnswersAdminRequest) (entity.GetQuestionAnswersAdminResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.GetQuestionAnswersAdminItem
	}
	var (
		res   = entity.GetQuestionAnswersAdminResponse{}
		data  = make([]dao, 0, req.Paginate)
		arg   = make([]any, 0, 3)
		query = strings.Builder{}
	)
	res.Items = make([]entity.GetQuestionAnswersAdminItem, 0, req.Paginate)

	query.WriteString(`
		SELECT
			COUNT(*) OVER() AS total_data,
			qa.id,
			qa.user_id,
			u.first_name,
			u.last_name,
			u.email,
			ud.profile_picture_url,
			qa.message,
			qa.created_at,
			qa.entity_type
		FROM
			question_answers qa
		LEFT JOIN users u ON u.id = qa.user_id
		LEFT JOIN user_details ud ON ud.user_id = u.id
		WHERE
			qa.deleted_at IS NULL
			AND qa.parent_id = ?
		ORDER BY qa.id ASC
		LIMIT ? OFFSET ?
	`)
	arg = append(arg, req.QuestionId, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx,
		&data,
		r.db.Rebind(query.String()),
		arg...,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetQuestionAnswersAdmin failed to get question answers")
		return res, err
	}

	for _, d := range data {
		d.GetQuestionAnswersAdminItem.EntityTypeFormatted = strings.ReplaceAll(d.GetQuestionAnswersAdminItem.EntityType, "_", " ")
		res.Items = append(res.Items, d.GetQuestionAnswersAdminItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)
	return res, nil
}

func (r *qaRepository) DeleteQuestionAnswer(ctx context.Context, req *entity.DeleteQuestionAnswerRequest) error {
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
