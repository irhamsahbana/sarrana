package integration

import (
	"codebase-app/internal/adapter"
	"context"
	"strings"

	"codebase-app/internal/integration/fcm/entity"

	"firebase.google.com/go/messaging"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type FCMContract interface {
	SetUserToken(ctx context.Context, userId, token string) error
	DeleteUserToken(ctx context.Context, del []invalidToken) error
	SendNotifToUser(ctx context.Context, req *entity.NotifyUserRequest) error

	SendNotificationById(ctx context.Context, req *entity.NotificationRequest) error
}

type invalidToken struct {
	UserId string
	Token  string
}

type fcm struct {
	client *messaging.Client
	db     *sqlx.DB
}

func NewFCMIntegration() FCMContract {
	f := &fcm{
		db:     adapter.Adapters.CrownersPostgres,
		client: adapter.Adapters.CrownersFirebaseMessaging,
	}

	return f
}

func (f *fcm) SetUserToken(ctx context.Context, userId, token string) error {
	query := "INSERT INTO user_fcm_tokens (user_id, fcm_token) VALUES (?, ?) ON CONFLICT (user_id, fcm_token) DO NOTHING"
	_, err := f.db.ExecContext(ctx, f.db.Rebind(query), userId, token)
	if err != nil {
		log.Error().Err(err).Str("user_id", userId).Str("token", token).Msg("fcm::SetUserToken failed to set user token")
		return err
	}
	return nil
}

func (f *fcm) getUserToken(ctx context.Context, userId string) ([]string, error) {
	var tokens = []string{}
	query := "SELECT fcm_token FROM user_fcm_tokens WHERE user_id = ?"
	err := f.db.SelectContext(ctx, &tokens, f.db.Rebind(query), userId)
	if err != nil {
		log.Error().Err(err).Str("user_id", userId).Msg("fcm::GetUserToken failed to get user token")
		return nil, err
	}
	return tokens, nil
}

func (f *fcm) DeleteUserToken(ctx context.Context, deletes []invalidToken) error {
	var query strings.Builder
	var lastIndex = len(deletes) - 1

	query.WriteString(`DELETE FROM user_fcm_tokens WHERE (user_id, fcm_token) IN (`)
	for index, d := range deletes {
		query.WriteString(`('` + d.UserId + `', '` + d.Token + `')`)
		if index != lastIndex {
			query.WriteString(", ")
		}
	}
	query.WriteString(")")

	_, err := f.db.ExecContext(ctx, query.String())
	if err != nil {
		log.Error().Err(err).Msg("fcm::DeleteUserToken failed to delete user token")
		return err
	}

	return nil
}

func (f *fcm) SendNotifToUser(ctx context.Context, req *entity.NotifyUserRequest) error {
	tokens, err := f.getUserToken(ctx, req.NotifiedUserId)
	if err != nil {
		return err
	}

	invalidTokens := []invalidToken{}
	for _, token := range tokens {
		data := map[string]string{}
		msg := &messaging.Message{
			Token: token,
			Notification: &messaging.Notification{
				Title: req.Title,
				Body:  req.Body,
			},
		}

		if req.Link != "" {
			data["link"] = req.Link
		}

		if req.Payload != "" {
			data["payload"] = req.Payload
		}

		if len(data) > 0 {
			msg.Data = data
		}

		_, err := f.client.Send(ctx, msg)
		if err != nil {
			invalidTokens = append(invalidTokens, invalidToken{UserId: req.NotifiedUserId, Token: token})
			f.InvalidTokenLog(err, req.NotifiedUserId, token)
		}
	}

	if len(invalidTokens) > 0 {
		_ = f.DeleteUserToken(ctx, invalidTokens)
	}

	return nil
}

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
			data["link"] = *notif.Link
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

func (f *fcm) InvalidTokenLog(err error, userId, Token string) {
	if messaging.IsInvalidArgument(err) {
		log.Error().Err(err).Str("user_id", userId).Str("token", Token).Str("condition", "invalid_token").Msg("fcm::InvalidTokenLog failed to send notification")
	} else if messaging.IsRegistrationTokenNotRegistered(err) {
		log.Error().Err(err).Str("user_id", userId).Str("token", Token).Str("condition", "not_registered").Msg("fcm::InvalidTokenLog failed to send notification")
	} else {
		log.Error().Err(err).Str("user_id", userId).Str("token", Token).Msg("fcm::InvalidTokenLog failed to send notification")
	}
}
