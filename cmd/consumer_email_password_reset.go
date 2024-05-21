package cmd

// import (
// 	"codebase-app/internal/infrastructure"
// 	"codebase-app/internal/repositories/event"
// 	"encoding/json"

// 	"github.com/nats-io/nats.go/jetstream"
// 	"github.com/rs/zerolog/log"
// 	"gopkg.in/gomail.v2"
// )

// func EmailPasswordResetHandler(msg jetstream.Msg) {
// 	payload := &event.PasswordResetPayload{}

// 	err := json.Unmarshal(msg.Data(), payload)
// 	if err != nil {
// 		log.Error().Err(err).Msg("consumer::PasswordResetHandler::Error while unmarshalling payload")
// 		if err := msg.Ack(); err != nil {
// 			log.Error().Err(err).Msg("consumer::PasswordResetHandler::Error while rejecting message")
// 		}
// 		return
// 	}

// 	err = sendPasswordReset([]string{payload.Email}, payload)
// 	if err != nil {
// 		log.Error().Err(err).Msg("consumer::PasswordResetHandler::Error while sending email")
// 		if err := msg.Ack(); err != nil {
// 			log.Error().Err(err).Msg("consumer::PasswordResetHandler::Error while rejecting message")
// 		}
// 		return
// 	}

// 	if err := msg.Ack(); err != nil {
// 		log.Error().Err(err).Msg("consumer::PasswordResetHandler::Error while acknowledging message")
// 	}
// }

// func sendPasswordReset(to []string, payload *event.PasswordResetPayload) error {
// 	var (
// 		mail             = infrastructure.Envs.Mail
// 		feUrl            = infrastructure.Envs.FrontendURL
// 		mailSmtpHost     = mail.Host
// 		mailSmtpPort     = mail.Port
// 		mailSmtpUsername = mail.Username
// 		mailSmtpPassword = mail.Password
// 	)

// 	body := `
// 		<!DOCTYPE html>
// 		<html>
// 		<head>
// 			<title>Password Reset</title>
// 		</head>
// 		<body>
// 			<p>Click the link below to reset your password</p>
// 			<a href="` + feUrl.BaseURL + feUrl.PasswordReset + `?` + payload.Token + `">Reset Password</a>
// 		</body>
// 		</html>
// 	`

// 	mailer := gomail.NewMessage()
// 	mailer.SetHeader("From", "Venatronics <"+mailSmtpUsername+">")
// 	mailer.SetHeader("To", to...)
// 	mailer.SetHeader("Subject", "Password Reset")
// 	mailer.SetBody("text/html", body)

// 	dialer := gomail.NewDialer(mailSmtpHost, mailSmtpPort, mailSmtpUsername, mailSmtpPassword)
// 	err := dialer.DialAndSend(mailer)
// 	if err != nil {
// 		log.Error().Err(err).Msg("consumer::sendPasswordReset::Error while sending email")
// 		return err
// 	}

// 	return nil
// }
