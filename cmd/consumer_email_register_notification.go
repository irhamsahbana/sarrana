package cmd

// import (
// 	"codebase-app/internal/infrastructure"
// 	"codebase-app/internal/repositories/event"
// 	"encoding/json"

// 	"github.com/nats-io/nats.go/jetstream"
// 	"github.com/rs/zerolog/log"
// 	"gopkg.in/gomail.v2"
// )

// func EmailRegisterNotificationHandler(msg jetstream.Msg) {
// 	payload := &event.EmailRegisterNotificationPayload{}

// 	err := json.Unmarshal(msg.Data(), payload)
// 	if err != nil {
// 		log.Error().Err(err).Msg("consumer::EmailVerificationHandler::Error while unmarshalling payload")
// 		if err := msg.Ack(); err != nil {
// 			log.Error().Err(err).Msg("consumer::EmailVerificationHandler::Error while rejecting message")
// 		}
// 		return
// 	}

// 	err = sendEmailRegisterNotification([]string{payload.Email})
// 	if err != nil {
// 		log.Error().Err(err).Msg("consumer::EmailVerificationHandler::Error while sending email")
// 		if err := msg.Ack(); err != nil {
// 			log.Error().Err(err).Msg("consumer::EmailVerificationHandler::Error while rejecting message")
// 		}
// 		return
// 	}
// 	if err := msg.Ack(); err != nil {
// 		log.Error().Err(err).Msg("consumer::EmailVerificationHandler::Error while acknowledging message")
// 	}
// }

// func sendEmailRegisterNotification(to []string) error {
// 	var (
// 		mail             = infrastructure.Envs.Mail
// 		mailSmtpHost     = mail.Host
// 		mailSmtpPort     = mail.Port
// 		mailSmtpUsername = mail.Username
// 		mailSmtpPassword = mail.Password
// 	)

// 	body := `
// 		<!DOCTYPE html>
// 		<html>
// 		<head>
// 			<title>Email was registered</title>
// 			<p>Your email has been registered to be our customer.</p>
// 		</head>
// 		<body>
// 			<p>
// 		</body>
// 		</html>
// 	`

// 	mailer := gomail.NewMessage()
// 	mailer.SetHeader("From", "Venatronics <"+mailSmtpUsername+">")
// 	mailer.SetHeader("To", to...)
// 	mailer.SetHeader("Subject", "Venatronics")
// 	mailer.SetBody("text/html", body)

// 	dialer := gomail.NewDialer(mailSmtpHost, mailSmtpPort, mailSmtpUsername, mailSmtpPassword)
// 	err := dialer.DialAndSend(mailer)
// 	if err != nil {
// 		log.Error().Err(err).Msg("consumer::sendEmailVerification::Error while sending email")
// 		return err
// 	}

// 	return nil
// }
