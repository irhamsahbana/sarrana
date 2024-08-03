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
	tokens, err := f.getUserToken(ctx, req.UserId)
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
			if messaging.IsInvalidArgument(err) {
				log.Error().Err(err).Str("user_id", req.UserId).Str("token", token).Str("condition", "invalid_token").Msg("fcm::SendNotifToUser failed to send notification")
				invalidTokens = append(invalidTokens, invalidToken{UserId: req.UserId, Token: token})
			} else if messaging.IsRegistrationTokenNotRegistered(err) {
				log.Error().Err(err).Str("user_id", req.UserId).Str("token", token).Str("condition", "not_registered").Msg("fcm::SendNotifToUser failed to send notification")
				invalidTokens = append(invalidTokens, invalidToken{UserId: req.UserId, Token: token})
			} else {
				log.Error().Err(err).Str("user_id", req.UserId).Str("token", token).Msg("fcm::SendNotifToUser failed to send notification")
			}
		}
	}

	if len(invalidTokens) > 0 {
		_ = f.DeleteUserToken(ctx, invalidTokens)
	}

	return nil
}
