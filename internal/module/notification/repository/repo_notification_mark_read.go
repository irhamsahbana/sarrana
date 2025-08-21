package repository

import (
	"codebase-app/internal/module/notification/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *NotifRepository) MarkAllAsRead(ctx context.Context, req *entity.MarkAllAsReadRequest) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE
			notifications
		SET
			is_read = true
		WHERE
			notified_user_id = $1
	`, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::MarkAllAsRead failed to query")
		return err
	}

	return nil
}
