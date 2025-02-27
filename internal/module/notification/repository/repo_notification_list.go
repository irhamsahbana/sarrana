package repository

import (
	"codebase-app/internal/infrastructure/config"
	"codebase-app/internal/module/notification/entity"
	"context"
	"strings"

	"github.com/rs/zerolog/log"
)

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
			n.id,
			n.entity_type,
			n.entity_id,
			n.title,
			n.message,
			n.link,
			n.is_read,
			n.created_at,
			nru.id AS notifier_user_id,
			CASE
				WHEN b.license_url IS NOT NULL THEN b.name
				WHEN b.license_url IS NULL AND nru.username IS NOT NULL THEN nru.username
				ELSE 'Admin'
			END AS notifier_first_name,
			'' AS notifier_last_name,
			b.image_url AS notifier_profile_picture_url,
			bl.image_url AS entity_picture_url
		FROM
			notifications n
		LEFT JOIN
			users nru ON n.notifier_user_id = nru.id
		LEFT JOIN
			businesses b ON n.notifier_user_id = b.user_id
		LEFT JOIN
			business_listings bl on b.id = bl.business_id
		WHERE
			notified_user_id = ?
		ORDER BY
			n.id DESC
		LIMIT ? OFFSET ?
	`)

	args = append(args, req.UserId, req.UserId, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query.String()), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::GetNotifications failed to query")
		return res, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.NotifItem)

		if d.Link != nil {
			var link string
			if strings.Contains(*d.Link, "{{client_base_url}}") {
				link = strings.Replace(*d.Link, "{{client_base_url}}", config.Envs.FrontendURL.ClientBaseURL, -1)
				res.Items[len(res.Items)-1].Link = &link
			} else if strings.Contains(*d.Link, "{{admin_base_url}}") {
				link = strings.Replace(*d.Link, "{{admin_base_url}}", config.Envs.FrontendURL.AdminBaseURL, -1)
				res.Items[len(res.Items)-1].Link = &link
			} else if strings.Contains(*d.Link, "{{commercial_base_url}}") {
				link = strings.Replace(*d.Link, "{{commercial_base_url}}", config.Envs.FrontendURL.CommercialBaseURL, -1)
				res.Items[len(res.Items)-1].Link = &link
			} else if strings.Contains(*d.Link, "{{businesses_base_url}}") {
				link = strings.Replace(*d.Link, "{{businesses_base_url}}", config.Envs.FrontendURL.BusinessBaseURL, -1)
				res.Items[len(res.Items)-1].Link = &link
			} else {
				res.Items[len(res.Items)-1].Link = d.Link
			}
		}
	}

	if len(res.Items) > 0 {
		res.Meta.TotalData = data[0].TotalData
		res.UnreadNotif = data[0].UnreadNotif
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}
