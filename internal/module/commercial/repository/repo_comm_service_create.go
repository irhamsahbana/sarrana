package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) CreateCommercialService(ctx context.Context, req *entity.CreateCommServiceReq) error {
	query := `INSERT INTO commercial_services (id, name, is_accepted) VALUES (?, ?, TRUE)`
	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), ulid.Make().String(), req.Name)
	if err != nil {
		log.Error().Err(err).Msg("commercialRepo::CreateCommercialService - Failed to create commercial service")
		return err
	}

	return nil
}

func (r *commercialRepo) UpdateCommercialService(ctx context.Context, req *entity.UpdateCommercialServiceReq) error {
	query := `
		UPDATE commercial_services
		SET
			name = ?,
			is_accepted = ?
		WHERE id = ?`
	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.Name, req.IsAccepted, req.Id)
	if err != nil {
		log.Error().Err(err).Msg("commercialRepo::UpdateCommercialService - Failed to update commercial service")
		return err
	}

	return nil
}
