package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *businessRepo) CreateService(ctx context.Context, req *entity.CreateServiceReq) error {
	var exist bool
	queryCheck := `
		SELECT EXISTS(
			SELECT 1
			FROM business_services
			WHERE UPPER(name) = UPPER(?)
		)
	`

	err := r.db.GetContext(ctx, &exist, r.db.Rebind(queryCheck), req.Name)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateService - Failed to check if service name exists")
		return err
	}

	if exist {
		log.Warn().Any("payload", req).Msg("repo::CreateService - Service name already exists")
		return errmsg.NewHttpErrors(409).Add("name", "service name already exists.")
	}

	query := `INSERT INTO business_services (id, name, is_accepted) VALUES (?, ?, TRUE)`
	_, err = r.db.ExecContext(ctx, r.db.Rebind(query), ulid.Make().String(), req.Name)
	if err != nil {
		log.Error().Err(err).Msg("repo::CreateService - Failed to create commercial service")
		return err
	}

	return nil
}

func (r *businessRepo) UpdateService(ctx context.Context, req *entity.UpdateServiceReq) error {
	// checking if there is same service name, except the current service
	var exist bool
	queryCheck := `
		SELECT EXISTS(
			SELECT 1
			FROM business_services
			WHERE UPPER(name) = UPPER(?)
			AND id != ?
		)
	`

	err := r.db.GetContext(ctx, &exist, r.db.Rebind(queryCheck), req.Name, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateService - Failed to check if service name exists")
		return err
	}

	if exist {
		return errmsg.NewHttpErrors(409).Add("name", "service name already exists.")
	}

	query := `
		UPDATE business_services
		SET
			name = ?,
			is_accepted = ?
		WHERE id = ?`
	_, err = r.db.ExecContext(ctx, r.db.Rebind(query), req.Name, req.IsAccepted, req.Id)
	if err != nil {
		log.Error().Err(err).Msg("repo::UpdateService - Failed to update commercial service")
		return err
	}

	return nil
}
