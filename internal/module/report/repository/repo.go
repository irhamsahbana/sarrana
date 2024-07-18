package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/report/entity"
	"codebase-app/internal/module/report/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

type reportRepository struct {
	db *sqlx.DB
}

func NewReportRepository() ports.ReportRepository {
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
	isExist, err := r.CheckEntityExist(ctx, req.EntityId, req.EntityType)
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
		log.Error().Err(err).Msg("repo::CreateReport - failed to create report")
		return err
	}

	return nil
}

func (r *reportRepository) CheckEntityExist(ctx context.Context, entityId, table string) (bool, error) {
	var (
		isExist = false
		query   = `SELECT EXISTS(SELECT 1 FROM ` + table + ` WHERE id = $1)`
	)

	if err := r.db.GetContext(ctx, &isExist, query, entityId); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		log.Error().Err(err).Msg("repo::CheckEntityExist - failed to check entity exist")
		return false, err
	}

	return isExist, nil
}
