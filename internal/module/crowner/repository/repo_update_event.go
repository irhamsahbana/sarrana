package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) UpdateEventVisibility(ctx context.Context, req *dto.UpdatePubEventVisibilityRequest) error {
	query := `
		UPDATE
			crowners
		SET
			is_visible = :is_visible,
			updated_at = NOW()
		WHERE
			id = :id AND user_id = :user_id AND deleted_at IS NULL
	`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEventVisibility failed to prepare named context")
		return err
	}
	defer nstmt.Close()

	arg := map[string]any{
		"id":         req.EventId,
		"user_id":    req.UserId,
		"is_visible": req.Visibility,
	}

	_, err = nstmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEventVisibility failed to execute named context")
		return err
	}

	return nil
}
