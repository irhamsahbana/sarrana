package integration

import (
	"codebase-app/internal/integration/fcm/entity"
	"context"

	"firebase.google.com/go/messaging"
	"github.com/rs/zerolog/log"
)

func (f *fcm) SubcribeToTopic(ctx context.Context, topic string, tokens []string) error {
	_, err := f.client.SubscribeToTopic(ctx, tokens, topic)
	if err != nil {
		log.Error().Err(err).Str("topic", topic).Any("tokens", tokens).Msg("fcm::SubscribeToTopic failed to subscribe")
		return err
	}

	return nil
}

func (f *fcm) UnsubcribeFromTopic(ctx context.Context, topic string, tokens []string) error {
	_, err := f.client.UnsubscribeFromTopic(ctx, tokens, topic)
	if err != nil {
		log.Error().Err(err).Str("topic", topic).Any("tokens", tokens).Msg("fcm::UnsubscribeFromTopic failed to unsubscribe")
		return err
	}

	return nil
}

func (f *fcm) SendNotifToTopic(ctx context.Context, req *entity.NotifyTopicRequest) error {
	data := map[string]string{}
	msg := &messaging.Message{
		Topic: req.Topic,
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
		log.Error().Err(err).Str("topic", req.Topic).Msg("fcm::SendNotifToTopic failed to send notification")
		return err
	}

	return nil
}
