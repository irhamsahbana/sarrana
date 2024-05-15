package cmd

import (
	"encoding/json"

	"codebase-app/internal/infrastructure"
	"codebase-app/internal/repositories/event"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
	"gopkg.in/gomail.v2"
)

func EmailNewsletterHandler(msg jetstream.Msg) {
	payload := &event.EmailNewsletterPayload{}

	err := json.Unmarshal(msg.Data(), payload)
	if err != nil {
		log.Error().Err(err).Msg("consumer::EmailNewsletterHandler::Error while unmarshalling payload")
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Msg("consumer::EmailNewsletterHandler::Error while rejecting message")
		}
		return
	}

	err = sendEmailNewsletter(payload)
	if err != nil {
		log.Error().Err(err).Msg("consumer::EmailNewsletterHandler::Error while sending email")
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Msg("consumer::EmailNewsletterHandler::Error while rejecting message")
		}
		return
	}

	if err := msg.Ack(); err != nil {
		log.Error().Err(err).Msg("consumer::EmailNewsletterHandler::Error while acknowledging message")
	}
}

func sendEmailNewsletter(payload *event.EmailNewsletterPayload) error {
	var (
		mail             = infrastructure.Envs.Mail
		mailSmtpHost     = mail.Host
		mailSmtpPort     = mail.Port
		mailSmtpUsername = mail.Username
		mailSmtpPassword = mail.Password

		body string
	)

	if payload.ImgUrl != nil {
		body = `
			<h1> ` + payload.Subject + ` </h1>
			<img src="` + *payload.ImgUrl + `" alt="newsletter" style="width: 40%; height: auto;">
			<p>` + payload.Body + `</p>
		`
	} else {
		body = `
			<h1> ` + payload.Subject + ` </h1>
			<p>` + payload.Body + `</p>
		`
	}

	subject := `Venatronics Newsletter - ` + payload.Subject

	m := gomail.NewMessage()
	m.SetHeader("From", "Venatronics <"+mailSmtpUsername+">")
	m.SetHeader("To", payload.Email)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	d := gomail.NewDialer(mailSmtpHost, mailSmtpPort, mailSmtpUsername, mailSmtpPassword)

	if err := d.DialAndSend(m); err != nil {
		log.Error().Err(err).Msg("consumer::EmailNewsletterHandler::Error while sending email")
		return err
	}

	return nil
}
