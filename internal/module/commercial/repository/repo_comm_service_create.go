package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) CreateCommercialService(ctx context.Context, req *entity.CreateCommServiceReq) error {
	// checking if there is same service name
	var exist bool
	queryCheck := `
		SELECT EXISTS(
			SELECT 1
			FROM commercial_services
			WHERE UPPER(name) = UPPER(?)
		)
	`

	err := r.db.GetContext(ctx, &exist, r.db.Rebind(queryCheck), req.Name)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("commercialRepo::CreateCommercialService - Failed to check if service name exists")
		return err
	}

	if exist {
		return errmsg.NewHttpErrors(409).Add("name", "service name already exists.")
	}

	query := `INSERT INTO commercial_services (id, name, is_accepted) VALUES (?, ?, TRUE)`
	_, err = r.db.ExecContext(ctx, r.db.Rebind(query), ulid.Make().String(), req.Name)
	if err != nil {
		log.Error().Err(err).Msg("commercialRepo::CreateCommercialService - Failed to create commercial service")
		return err
	}

	return nil
}

func (r *commercialRepo) UpdateCommercialService(ctx context.Context, req *entity.UpdateCommercialServiceReq) error {
	// checking if there is same service name, except the current service
	var exist bool
	queryCheck := `
		SELECT EXISTS(
			SELECT 1
			FROM commercial_services
			WHERE UPPER(name) = UPPER(?)
			AND id != ?
		)
	`

	err := r.db.GetContext(ctx, &exist, r.db.Rebind(queryCheck), req.Name, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("commercialRepo::UpdateCommercialService - Failed to check if service name exists")
		return err
	}

	if exist {
		return errmsg.NewHttpErrors(409).Add("name", "service name already exists.")
	}

	query := `
		UPDATE commercial_services
		SET
			name = ?,
			is_accepted = ?
		WHERE id = ?`
	_, err = r.db.ExecContext(ctx, r.db.Rebind(query), req.Name, req.IsAccepted, req.Id)
	if err != nil {
		log.Error().Err(err).Msg("commercialRepo::UpdateCommercialService - Failed to update commercial service")
		return err
	}

	return nil
}
