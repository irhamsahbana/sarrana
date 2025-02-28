package cmd

import (
	"bytes"
	"codebase-app/internal/infrastructure/config"
	"codebase-app/pkg/types/event"
	"encoding/json"
	"html/template"
	"time"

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

	log.Info().Any("payload", payload.Log()).Msg("consumer::EmailPaymentHandler Received message")

	// format paid_at on field PaidAt from ISO8601 date and time to YYYY/MM/DD on field PaidAtFormatted
	paidAt, err := time.Parse(time.RFC3339, payload.PaidAt)
	if err != nil {
		log.Error().Err(err).Msg("consumer::EmailPaymentHandler Error while parsing PaidAt")
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Msg("consumer::EmailPaymentHandler Error while rejecting message")
		}
		return
	}

	// using vancouver timezone
	payload.PaidAtFormatted = paidAt.In(time.FixedZone("PST", -8*60*60)).Format("2006/01/02")

	err = sendEmailPayment([]string{payload.Email}, payload)
	if err != nil {
		log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::EmailPaymentHandler Error while sending email")
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::EmailPaymentHandler Error while rejecting message")
		}
		return
	}

	if err := msg.Ack(); err != nil {
		log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::EmailPaymentHandler Error while acknowledging message")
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

	m := gomail.NewMessage()
	m.SetAddressHeader("From", mailSmtpUsername, "Crowner Services Platform")
	m.SetHeader("To", to...)
	m.SetHeader("Subject", "Payment")

	body, err := constructPaymentEmailBody(payload)
	if err != nil {
		log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::sendEmailPayment Error while constructing email body")
		return err
	}

	m.SetBody("text/html", *body)

	d := gomail.NewDialer(mailSmtpHost, mailSmtpPort, mailSmtpUsername, mailSmtpPassword)
	err = d.DialAndSend(m)
	if err != nil {
		log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::sendEmailPayment Error while sending email")
		return err
	}

	return nil
}

func constructPaymentEmailBody(payload *event.EmailPaymentEventPayload) (*string, error) {
	tpl, err := template.ParseFiles("templates/email/payment.html")
	if err != nil {
		log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::constructPaymentEmailBody Error while parsing template")
		return nil, err
	}

	var body bytes.Buffer

	if err := tpl.Execute(&body, payload); err != nil {
		log.Error().Err(err).Any("payload", payload.Log()).Msg("consumer::constructPaymentEmailBody Error while executing template")
		return nil, err
	}

	bodyStr := body.String()

	return &bodyStr, nil
}
