package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) UpdateAcceptanceStatus(ctx context.Context, req *dto.UpdateAcceptanceStatusRequest) error {
	var (
		arg = make(map[string]any)
	)

	query := `
		UPDATE
			crowners
		SET
			acceptance_status = :acceptance_status,
			updated_at = NOW()
		WHERE
			id = :id
	`
	arg["id"] = req.CrownerId
	arg["acceptance_status"] = req.AcceptanceStatusInt

	if req.Role != "superadmin" && req.Role != "admin" {
		query += "AND user_id = :user_id"
		arg["user_id"] = req.UserId
	}

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateAcceptanceStatus failed to prepare named context")
		return err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateAcceptanceStatus failed to execute named context")
		return err
	}

	return nil
}
