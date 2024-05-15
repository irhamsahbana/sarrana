package cmd

import (
	"codebase-app/internal/infrastructure"
	"codebase-app/internal/repositories/event"
	"encoding/json"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
	"gopkg.in/gomail.v2"
)

func EmailVerificationHandler(msg jetstream.Msg) {
	payload := &event.EmailVerificationPayload{}

	err := json.Unmarshal(msg.Data(), payload)
	if err != nil {
		log.Error().Err(err).Msg("consumer::EmailVerificationHandler::Error while unmarshalling payload")
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Msg("consumer::EmailVerificationHandler::Error while rejecting message")
		}
		return
	}

	err = sendEmailVerification([]string{payload.Email}, payload)
	if err != nil {
		log.Error().Err(err).Msg("consumer::EmailVerificationHandler::Error while sending email")
		if err := msg.Ack(); err != nil {
			log.Error().Err(err).Msg("consumer::EmailVerificationHandler::Error while rejecting message")
		}
		return
	}
	if err := msg.Ack(); err != nil {
		log.Error().Err(err).Msg("consumer::EmailVerificationHandler::Error while acknowledging message")
	}
}

func sendEmailVerification(to []string, payload *event.EmailVerificationPayload) error {
	var (
		mail             = infrastructure.Envs.Mail
		feUrl            = infrastructure.Envs.FrontendURL
		mailSmtpHost     = mail.Host
		mailSmtpPort     = mail.Port
		mailSmtpUsername = mail.Username
		mailSmtpPassword = mail.Password
	)

	body := `
		<!DOCTYPE html>
		<html>
		<head>
			<title>Email Verification</title>
		</head>
		<body>
			<p>Click the link below to verify your email</p>
			<a href="` + feUrl.BaseURL + feUrl.EmailVerification + `?` + payload.Token + `">Verify Email</a>
		</body>
		</html>
	`

	mailer := gomail.NewMessage()
	mailer.SetHeader("From", "Venatronics <"+mailSmtpUsername+">")
	mailer.SetHeader("To", to...)
	mailer.SetHeader("Subject", "Email Verification")
	mailer.SetBody("text/html", body)

	dialer := gomail.NewDialer(mailSmtpHost, mailSmtpPort, mailSmtpUsername, mailSmtpPassword)
	err := dialer.DialAndSend(mailer)
	if err != nil {
		log.Error().Err(err).Msg("consumer::sendEmailVerification::Error while sending email")
		return err
	}

	return nil
}
