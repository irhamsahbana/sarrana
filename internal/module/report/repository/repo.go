package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure/config"
	"codebase-app/internal/module/report/entity"
	"codebase-app/internal/module/report/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

var _ ports.ReportRepository = &reportRepository{}

type reportRepository struct {
	db *sqlx.DB
}

func NewReportRepository() *reportRepository {
	return &reportRepository{
		db: adapter.Adapters.CrownersPostgres,
	}
}

func (r *reportRepository) GetReportReasons(ctx context.Context) ([]entity.ReportReason, error) {
	var (
		data []entity.ReportReason
	)

	query := `SELECT id, label FROM report_reasons`

	if err := r.db.SelectContext(ctx, &data, query); err != nil {
		log.Error().Err(err).Msg("repo::GetReportReasons - failed to get report reasons")
		return nil, err
	}

	return data, nil
}

func (r *reportRepository) CreateReport(ctx context.Context, req *entity.CreateReportRequest) error {
	isExist, err := r.IsEntityExist(ctx, req.EntityId, req.EntityType)
	if err != nil {
		return err
	}

	if !isExist {
		return errmsg.NewHttpErrors(404, errmsg.WithMessage("Entity not found"))
	}

	query := `INSERT INTO reports (id, user_id, entity_id, entity_type, message) VALUES ($1, $2, $3, $4, $5)`

	_, err = r.db.ExecContext(ctx, query,
		ulid.Make().String(),
		req.UserId,
		req.EntityId,
		req.EntityType,
		req.Message,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateReport - failed to create report")
		return err
	}

	return nil
}

func (r *reportRepository) IsEntityExist(ctx context.Context, entityId, table string) (bool, error) {
	var (
		isExist = false
		query   = `SELECT EXISTS(SELECT 1 FROM ` + table + ` WHERE id = $1)`
	)

	if err := r.db.GetContext(ctx, &isExist, query, entityId); err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Str("entity_id", entityId).Str("table", table).Msg("repo::CheckEntityExist - entity not found")
			return false, nil
		}
		log.Error().Err(err).Str("entity_id", entityId).Str("table", table).Msg("repo::CheckEntityExist - failed to check entity exist")
		return false, err
	}

	return isExist, nil
}

func (r *reportRepository) GetReports(ctx context.Context, req *entity.GetReportsRequest) (entity.GetReportsResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.GetReportsResponseItem
	}
	var (
		res   = entity.GetReportsResponse{}
		query = strings.Builder{}
		arg   = make([]any, 0, 3)
		data  = make([]dao, 0)
	)
	res.Items = make([]entity.GetReportsResponseItem, 0)

	query.WriteString(`
		SELECT
			COUNT(*) OVER() AS total_data,
			r.id,
			r.user_id,
			u.first_name,
			u.last_name,
			u.email,
			r.entity_type,
			r.is_action_taken,
			r.message,
			r.created_at,
			r.updated_at
		FROM reports r
		LEFT JOIN users u ON r.user_id = u.id
		WHERE
			1 = 1
	`)

	if req.EntityType != "" {
		query.WriteString(` AND r.entity_type = ?`)
		arg = append(arg, req.EntityType)
	}

	if req.IsActionTaken != "" {
		query.WriteString(` AND r.is_action_taken = ?`)
		arg = append(arg, req.IsActionTaken)
	}

	orderByMap := map[string]string{
		"oldest": "r.created_at ASC",
		"latest": "r.created_at DESC",
	}

	if orderBy, ok := orderByMap[req.OrderBy]; ok {
		query.WriteString(` ORDER BY ` + orderBy)
	} else {
		query.WriteString(` ORDER BY r.created_at DESC`)
	}

	query.WriteString(` LIMIT ? OFFSET ?`)
	arg = append(arg, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query.String()), arg...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetReports - failed to get reports")
		return res, err
	}

	for _, item := range data {
		item.EntityTypeFormatted = strings.ReplaceAll(item.EntityType, "_", " ")
		res.Items = append(res.Items, item.GetReportsResponseItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)
	return res, nil
}

func (r *reportRepository) GetReport(ctx context.Context, req *entity.GetReportRequest) (entity.GetReportResponse, error) {
	var (
		res = entity.GetReportResponse{}
	)

	query := `
		SELECT
			r.id,
			r.user_id,
			r.entity_type,
			u.first_name,
			u.last_name,
			u.email,
			ud.profile_picture_url,
			r.message,
			r.is_action_taken,
			r.created_at
		FROM reports r
		LEFT JOIN users u ON r.user_id = u.id
		LEFT JOIN user_details ud ON r.user_id = ud.user_id
		WHERE
			r.id = $1
			AND r.deleted_at IS NULL
	`

	if err := r.db.GetContext(ctx, &res, query, req.Id); err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repo::GetReport - report not found")
			return res, errmsg.NewHttpErrors(404, errmsg.WithMessage("Report not found"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::GetReport - failed to get report")
		return res, err
	}

	res.EntityTypeFormatted = strings.ReplaceAll(res.EntityType, "_", " ")

	return res, nil
}

func (r *reportRepository) TakeActionReport(ctx context.Context, req *entity.TakeActionReportRequest) error {
	query := `
		UPDATE reports
		SET
			is_action_taken = NOT is_action_taken,
			updated_at = NOW()
		WHERE
			id = $1
	`

	_, err := r.db.ExecContext(ctx, query, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::TakeActionReport - failed to take action report")
		return err
	}

	return nil
}

func (r *reportRepository) NotifySuperadmin(ctx context.Context, req *entity.NotifySuperadminRequest) (entity.NotifySuperadminResult, error) {
	type superadmin struct {
		Id string `db:"id"`
	}

	var (
		superadmins      []superadmin
		result           entity.NotifySuperadminResult
		notificationMaps = make([]map[string]any, 0)
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::NotifySuperadmin - failed to begin transaction")
		return result, err
	}
	defer func() {
		if err != nil {
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::NotifySuperadmin - failed to rollback transaction")
			}
		} else {
			err = tx.Commit()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::NotifySuperadmin - failed to commit transaction")
			}
		}
	}()

	err = tx.SelectContext(ctx, &superadmins, `
		SELECT
			u.id
		FROM
			users u
		JOIN
			roles ON u.role_id = roles.id
		WHERE
			roles.name = 'superadmin'
	`)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::NotifySuperadmin - failed to query superadmins")
		return result, err
	}

	query := `
		INSERT INTO notifications (
			id,
			notifier_user_id,
			notified_user_id,
			title,
			message,
			entity_type,
			entity_id,
			link
		) VALUES (:id, :notifier_user_id, :notified_user_id, :title, :message, :entity_type, :entity_id,:link)
	`

	var (
		notificationType    string
		notificationMessage string
		link                string
		FEUrl               = config.Envs.FrontendURL
	)

	switch req.Types {
	case "events":
		notificationType = "cronwers"
		notificationMessage = "said please check the events"
		link = config.Envs.FrontendURL.AdminBaseURL + FEUrl.AdminCrownerEventDetail + req.Id
	case "communities":
		notificationType = "crowners"
		notificationMessage = "said please check the communities"
		link = config.Envs.FrontendURL.AdminBaseURL + FEUrl.AdminCrownerCommunityDetail + req.Id
	case "community-tutors":
		notificationType = "crowners"
		notificationMessage = "said please check the community tutors"
		link = config.Envs.FrontendURL.AdminBaseURL + FEUrl.AdminCrownerTutorDetail + req.Id
	case "qna":
		notificationType = "question_answers"
		notificationMessage = "said please check the question answers"
		link = config.Envs.FrontendURL.AdminBaseURL + FEUrl.AdminDiscussionDetail + req.Id
	}

	for _, superadmin := range superadmins {
		notificationMaps = append(notificationMaps, map[string]any{
			"id":               ulid.Make().String(),
			"notifier_user_id": req.UserId,
			"notified_user_id": superadmin.Id,
			"entity_id":        req.Id,
			"title":            "New notification from admin",
			"message":          notificationMessage,
			"entity_type":      notificationType,
			"link":             link,
		})
	}

	_, err = tx.NamedExecContext(ctx, query, notificationMaps)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::NotifySuperadmin - failed to insert notifications")
		return result, err
	}

	// get admin name
	var adminName string
	query = tx.Rebind(`SELECT concat(first_name, ' ', last_name) FROM users WHERE id = ?`)
	err = tx.GetContext(ctx, &adminName, query, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::NotifySuperadmin - failed to get admin name")
		return result, err
	}

	result.Title = "New notification from admin"
	result.Body = adminName + " " + notificationMessage
	result.Link = link

	return result, nil
}
