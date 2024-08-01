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
		TotalData int `db:"total_data"`
		entity.NotifItem
	}

	var (
		query = strings.Builder{}
		args  = []interface{}{req.UserId, req.Paginate, (req.Page - 1) * req.Paginate}
		res   = entity.GetNotificationsResponse{}
		data  = make([]dao, 0, req.Paginate)
	)
	res.Items = make([]entity.NotifItem, 0, req.Paginate)

	query.WriteString(`
		SELECT
			COUNT(*) OVER() AS total_data,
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
