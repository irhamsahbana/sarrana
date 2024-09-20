package repository

import (
	"codebase-app/internal/module/report/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *reportRepository) CreateReport(ctx context.Context, req *entity.CreateReportRequest) error {
	isExist, err := r.IsEntityExist(ctx, req.EntityId, req.EntityType)
	if err != nil {
		return err
	}

	if !isExist {
		return errmsg.NewHttpErrors(404, errmsg.WithMessage("Entity not found"))
	}

	if req.EntityType != "crowners" {
		req.EntitySubType = nil
	}

	query := `
		INSERT INTO reports
			(id, user_id, entity_id, entity_type, entity_sub_type, message)
			VALUES (?, ?, ?, ?, ?, ?)`

	_, err = r.db.ExecContext(ctx, r.db.Rebind(query),
		ulid.Make().String(),
		req.UserId,
		req.EntityId,
		req.EntityType,
		req.EntitySubType,
		req.Message,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateReport - failed to create report")
		return err
	}

	return nil
}
