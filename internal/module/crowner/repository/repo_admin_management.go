package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) UpdateAcceptanceStatus(ctx context.Context, req *dto.UpdateAcceptanceStatusRequest) error {
	var (
		args = make([]any, 0)
	)

	query := `
		UPDATE
			crowners
		SET
			acceptance_status = ?,
			is_visible = ?,
			updated_at = NOW()
		WHERE
			id = ?
	`
	args = append(args, req.AcceptanceStatusInt)
	if req.AcceptanceStatusInt == 2 {
		args = append(args, true)
	} else {
		args = append(args, false)
	}
	args = append(args, req.CrownerId)

	_, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		log.Error().Err(err).Msg("repo::UpdateAcceptanceStatus - failed to update acceptance status")
		return err
	}

	return nil
}
