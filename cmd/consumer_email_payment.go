package cmd

import (
	"codebase-app/internal/infrastructure/config"
	"codebase-app/pkg"
	"codebase-app/pkg/types/event"
	"encoding/json"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
	"gopkg.in/gomail.v2"
)

func EmailPaymentHandler(msg jetstream.Msg) {
	payload := &event.EmailPaymentEventPayload{}

	err := json.Unmarshal(msg.Data(), payload)
	if err != nil {
		log.Error().Err(err).Msg("consumer::EmailPaymentHandler Error while unmarshalling payload")
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Msg("consumer::EmailPaymentHandler Error while rejecting message")
		}
		return
	}

	payloadLog := *payload
	payloadLog.Email = pkg.CensorEmail(payload.Email)
	log.Info().Any("payload", payloadLog).Msg("consumer::EmailPaymentHandler Received message")

	err = sendEmailPayment([]string{payload.Email}, payload)
	if err != nil {
		log.Error().Err(err).Any("payload", payloadLog).Msg("consumer::EmailPaymentHandler Error while sending email")
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Any("payload", payloadLog).Msg("consumer::EmailPaymentHandler Error while rejecting message")
		}
		return
	}

	if err := msg.Ack(); err != nil {
		log.Error().Err(err).Any("payload", payloadLog).Msg("consumer::EmailPaymentHandler Error while acknowledging message")
	}
}

func sendEmailPayment(to []string, payload *event.EmailPaymentEventPayload) error {
	var (
		mail             = config.Envs.Mail
		mailSmtpHost     = mail.Host
		mailSmtpPort     = mail.Port
		mailSmtpUsername = mail.Username
		mailSmtpPassword = mail.Password
	)

	body := `
		<!DOCTYPE html>
		<html>
		<head>
			<title>Payment</title>
		</head>
		<body>
			<h1>Payment</h1>
			<p>Hi, ` + payload.Name + `</p>
			<p>Thank you for your payment. Your invoice number is ` + payload.Invoice + `</p>
		</body>
		</html>
	`

	m := gomail.NewMessage()
	m.SetAddressHeader("From", mailSmtpUsername, "Crowner Services Platform")
	m.SetHeader("To", to...)
	m.SetHeader("Subject", "Payment")
	m.SetBody("text/html", body)

	d := gomail.NewDialer(mailSmtpHost, mailSmtpPort, mailSmtpUsername, mailSmtpPassword)
	err := d.DialAndSend(m)
	if err != nil {
		log.Error().Err(err).Any("payload", payload).Msg("consumer::sendEmailPayment Error while sending email")
		return err
	}

	return nil
}
