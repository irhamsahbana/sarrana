package integration

import (
	"codebase-app/internal/infrastructure/config"
	"codebase-app/internal/integration/fcm/entity"
	"context"
	"strings"

	"firebase.google.com/go/messaging"
	"github.com/rs/zerolog/log"
)

func (f *fcm) SendNotificationById(ctx context.Context, req *entity.NotificationRequest) error {
	type notification struct {
		Fname          string  `db:"first_name"`
		Lname          string  `db:"last_name"`
		NotifiedUserId string  `db:"notified_user_id"`
		Title          string  `db:"title"`
		Body           string  `db:"message"`
		Link           *string `db:"link"`
	}

	var notif notification

	query := `
	SELECT
		n.notified_user_id,
		n.title,
		n.message,
		n.link,
		u.first_name,
		u.last_name
	FROM
		notifications n
	JOIN
		users u
	ON
		n.notified_user_id = u.id
	WHERE
		n.id = ?`
	if err := f.db.GetContext(ctx, &notif, f.db.Rebind(query), req.NotificationId); err != nil {
		log.Error().Err(err).Str("notification_id", req.NotificationId).Msg("fcm::SendNotification failed to get notification")
		return err
	}

	tokens, err := f.getUserToken(ctx, notif.NotifiedUserId)
	if err != nil {
		return err
	}

	invalidTokens := []invalidToken{}
	for _, token := range tokens {
		data := map[string]string{}
		msg := &messaging.Message{
			Token: token,
			Notification: &messaging.Notification{
				Title: notif.Title,
				Body:  notif.Fname + " " + notif.Lname + " " + notif.Body,
			},
		}

		if notif.Link != nil {
			if strings.Contains(*notif.Link, "{{client_base_url}}") {
				data["link"] = strings.Replace(*notif.Link, "{{client_base_url}}", config.Envs.FrontendURL.ClientBaseURL, -1)
			} else if strings.Contains(*notif.Link, "{{admin_base_url}}") {
				data["link"] = strings.Replace(*notif.Link, "{{admin_base_url}}", config.Envs.FrontendURL.AdminBaseURL, -1)
			} else {
				data["link"] = *notif.Link
			}
		}

		if req.Payload != "" {
			data["payload"] = req.Payload
		}

		if len(data) > 0 {
			msg.Data = data
		}

		_, err := f.client.Send(ctx, msg)
		if err != nil {
			if messaging.IsMessageRateExceeded(err) {
				log.Error().Err(err).Str("user_id", notif.NotifiedUserId).Str("token", token).Msg("fcm::SendNotificationById failed to send notification")
				continue
			}
			invalidTokens = append(invalidTokens, invalidToken{UserId: notif.NotifiedUserId, Token: token})
			f.InvalidTokenLog(err, notif.NotifiedUserId, token)
		}
	}

	if len(invalidTokens) > 0 {
		_ = f.DeleteUserToken(ctx, invalidTokens)
	}

	return nil
}
