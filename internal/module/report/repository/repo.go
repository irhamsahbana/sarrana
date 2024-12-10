package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/report/entity"
	"codebase-app/internal/module/report/ports"
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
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

func (r *reportRepository) IsEntityExist(ctx context.Context, entityId, table string) (bool, error) {
	var tables = map[string]string{
		"crowners":         "crowners",
		"question_answers": "question_answers",
		"commercials":      "commercial_listings",
	}

	var (
		isExist = false
		query   = `SELECT EXISTS(SELECT 1 FROM ` + tables[table] + ` WHERE id = $1)`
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
