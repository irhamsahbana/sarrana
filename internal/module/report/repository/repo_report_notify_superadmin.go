package repository

import (
	"codebase-app/internal/infrastructure/config"
	"codebase-app/internal/module/report/entity"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *reportRepository) NotifySuperadmin(ctx context.Context, req *entity.NotifySuperadminRequest) (entity.NotifySuperadminResult, error) {
	type superadmin struct {
		Id string `db:"id"`
	}

	var (
		superadmins      []superadmin
		result           entity.NotifySuperadminResult
		notificationMaps = make([]map[string]any, 0)
		logErr           = log.Error().Any("payload", req)
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		logErr.Err(err).Msg("repo::NotifySuperadmin - failed to begin transaction")
		return result, err
	}
	defer func() {
		if err != nil {
			err = tx.Rollback()
			if err != nil {
				logErr.Err(err).Msg("repo::NotifySuperadmin - failed to rollback transaction")
			}
		} else {
			err = tx.Commit()
			if err != nil {
				logErr.Err(err).Msg("repo::NotifySuperadmin - failed to commit transaction")
			}
		}
	}()

	err = tx.SelectContext(ctx, &superadmins, `
		SELECT
			u.id
		FROM
			users u
		JOIN
			roles ON u.role_id = roles.id
		WHERE
			roles.name = 'superadmin'
	`)
	if err != nil {
		logErr.Err(err).Msg("repo::NotifySuperadmin - failed to query superadmins")
		return result, err
	}

	query := `
		INSERT INTO notifications (
			id,
			notifier_user_id,
			notified_user_id,
			title,
			message,
			entity_type,
			entity_sub_type,
			entity_id,
			link
		) VALUES (
			:id, :notifier_user_id,
			:notified_user_id, :title,
			:message, :entity_type, :entity_sub_type,
			:entity_id, :link
		)
	`

	var (
		notificationType    string
		notificationMessage string
		link                string
		FEUrl               = config.Envs.FrontendURL
	)

	switch req.EntityType {
	case "crowners":
		notificationType = "crowners"
		if req.EntitySubType != nil {
			switch *req.EntitySubType {
			case "events":
				notificationMessage = "said please check the events"
				link = config.Envs.FrontendURL.AdminBaseURL + FEUrl.AdminCrownerEventDetail + req.Id
			case "communities":
				notificationMessage = "said please check the communities"
				link = config.Envs.FrontendURL.AdminBaseURL + FEUrl.AdminCrownerCommunityDetail + req.Id
			case "community-tutors":
				notificationMessage = "said please check the community tutors"
				link = config.Envs.FrontendURL.AdminBaseURL + FEUrl.AdminCrownerTutorDetail + req.Id
			}
		}
	case "question_answers":
		notificationType = "question_answers"
		notificationMessage = "said please check the question answers"
		link = config.Envs.FrontendURL.AdminBaseURL + FEUrl.AdminDiscussionDetail + req.Id
		req.EntitySubType = nil
	}

	for _, superadmin := range superadmins {
		notificationMaps = append(notificationMaps, map[string]any{
			"id":               ulid.Make().String(),
			"notifier_user_id": req.UserId,
			"notified_user_id": superadmin.Id,
			"entity_id":        req.Id,
			"title":            "New notification from admin",
			"message":          notificationMessage,
			"entity_type":      notificationType,
			"entity_sub_type":  req.EntitySubType,
			"link":             link,
		})
	}

	_, err = tx.NamedExecContext(ctx, query, notificationMaps)
	if err != nil {
		logErr.Err(err).Msg("repo::NotifySuperadmin - failed to insert notifications")
		return result, err
	}

	// get admin name
	var adminName string
	query = tx.Rebind(`SELECT concat(first_name, ' ', last_name) FROM users WHERE id = ?`)
	err = tx.GetContext(ctx, &adminName, query, req.UserId)
	if err != nil {
		logErr.Err(err).Msg("repo::NotifySuperadmin - failed to get admin name")
		return result, err
	}

	result.Title = "New notification from admin"
	result.Body = adminName + " " + notificationMessage
	result.Link = link

	return result, nil
}
