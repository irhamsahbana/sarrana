package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/notification/entity"
	"codebase-app/internal/module/notification/ports"
	"context"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type NotifRepository struct {
	db *sqlx.DB
}

func NewNotifRepository() ports.NotificationRepository {
	return &NotifRepository{
		db: adapter.Adapters.CrownersPostgres,
	}
}

func (r *NotifRepository) GetNotifications(ctx context.Context, req *entity.GetNotificationsRequest) (entity.GetNotificationsResponse, error) {
	type dao struct {
		TotalData   int `db:"total_data"`
		UnreadNotif int `db:"unread_notifications"`
		entity.NotifItem
	}

	var (
		query = strings.Builder{}
		args  = make([]any, 0, 4)
		res   = entity.GetNotificationsResponse{}
		data  = make([]dao, 0, req.Paginate)
	)
	res.Items = make([]entity.NotifItem, 0, req.Paginate)

	query.WriteString(`
		WITH unread AS (
			SELECT COUNT(*) AS unread_notifications
			FROM notifications
			WHERE notified_user_id = ? AND is_read = FALSE
		)
		SELECT
			COUNT(*) OVER() AS total_data,
			(SELECT unread_notifications FROM unread) AS unread_notifications,
			id,
			title,
			message,
			link,
			is_read
		FROM
			notifications
		WHERE
			notified_user_id = ?
		ORDER BY
			created_at DESC
		LIMIT ? OFFSET ?
	`)

	args = append(args, req.UserId, req.UserId, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query.String()), args...)
	if err != nil {
		log.Error().Err(err).Msg("repository::GetNotifications failed to query")
		return res, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.NotifItem)
	}

	if len(res.Items) > 0 {
		res.Meta.TotalData = data[0].TotalData
		res.UnreadNotif = data[0].UnreadNotif
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}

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
		log.Error().Err(err).Msg("repository::MarkAllAsRead failed to query")
		return err
	}

	return nil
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
		log.Error().Err(err).Msg("repository::UnreadNotifCounter failed to query")
		return 0, err
	}

	return count, nil
}
