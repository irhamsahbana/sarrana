package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/notification/entity"
	"codebase-app/internal/module/notification/ports"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

var _ ports.NotificationRepository = &NotifRepository{}

type NotifRepository struct {
	db *sqlx.DB
}

func NewNotifRepository() *NotifRepository {
	return &NotifRepository{
		db: adapter.Adapters.CrownersPostgres,
	}
}

func (r *NotifRepository) UnreadNotifCounter(ctx context.Context, userId string) (int, error) {
	var count int
	err := r.db.GetContext(ctx, &count, `
		SELECT
			COUNT(*) AS unread_notifications
		FROM
			notifications
		WHERE
			notified_user_id = $1 AND is_read = FALSE
	`, userId)
	if err != nil {
		log.Error().Err(err).Any("user_id", userId).Msg("repository::UnreadNotifCounter failed to query")
		return 0, err
	}

	return count, nil
}

func (r *NotifRepository) AddFCMToken(ctx context.Context, req *entity.AddFCMTokenRequest) error {
	query := `
		INSERT INTO user_fcm_tokens
			(user_id, fcm_token)
		VALUES
			(?, ?)
		ON CONFLICT (user_id, fcm_token) DO NOTHING
	`

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.UserId, req.Token)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::AddFCMToken failed to query")
		return err
	}
	return nil
}
