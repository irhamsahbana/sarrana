package cmd

// import (
// 	"codebase-app/internal/infrastructure"
// 	"codebase-app/internal/repositories/event"
// 	"encoding/json"
// 	"fmt"

// 	"github.com/nats-io/nats.go/jetstream"
// 	"github.com/rs/zerolog/log"
// 	"gopkg.in/gomail.v2"
// )

// func EmailInquiryNotification(msg jetstream.Msg) {
// 	payload := &event.InquiryNotificationPayload{}

// 	err := json.Unmarshal(msg.Data(), payload)
// 	if err != nil {
// 		log.Error().Err(err).Msg("consumer::InquiryNotificationHandler::Error while unmarshalling payload")
// 		if err := msg.Ack(); err != nil {
// 			log.Error().Err(err).Msg("consumer::InquiryNotificationHandler::Error while rejecting message")
// 		}
// 		return
// 	}

// 	err = sendInquiryNotification([]string{infrastructure.Envs.AdminEmail.Address}, payload)
// 	if err != nil {
// 		log.Error().Err(err).Msg("consumer::InquiryNotificationHandler::Error while sending email")
// 		if err := msg.Ack(); err != nil {
// 			log.Error().Err(err).Msg("consumer::InquiryNotificationHandler::Error while rejecting message")
// 		}
// 		return
// 	}

// 	if err := msg.Ack(); err != nil {
// 		log.Error().Err(err).Msg("consumer::InquiryNotificationHandler::Error while acknowledging message")
// 	}
// }

// func sendInquiryNotification(to []string, payload *event.InquiryNotificationPayload) error {
// 	var (
// 		mail             = infrastructure.Envs.Mail
// 		mailSmtpHost     = mail.Host
// 		mailSmtpPort     = mail.Port
// 		mailSmtpUsername = mail.Username
// 		mailSmtpPassword = mail.Password
// 	)

// 	phone := "-"
// 	Message := "-"
// 	if payload.Phone != nil {
// 		phone = *payload.Phone
// 	}
// 	if payload.Message != nil {
// 		Message = *payload.Message
// 	}

// 	body := `
// 		<!DOCTYPE html>
// 		<html>
// 			<head>
// 				<title>Inquiry Notification</title>
// 			</head>
// 			<body>
// 				<p>Hi Administrator, you have new inquired product</p>
// 				<p>From : ` + payload.InquirerEmail + `</p>
// 				<p>Product Details:</p>
// 				<p>Part Number : ` + payload.PartNumber + `</p>
// 				<p>Manufacturer : ` + payload.Manufacturer + `</p>
// 				<p>Quantity : ` + fmt.Sprintf("%d", payload.Qty) + `</p>
// 				<p>Target Price : ` + fmt.Sprintf("%.4f", payload.TargetPrice) + `</p>
// 				<p>Country : ` + payload.Country + `</p>
// 				<p>Phone : ` + phone + `</p>
// 				<p>Message : ` + Message + `</p>
// 			</body>
// 		</html>
// 	`

// 	mailer := gomail.NewMessage()
// 	mailer.SetHeader("From", "Venatronics <"+mailSmtpUsername+">")
// 	mailer.SetHeader("To", to...)
// 	mailer.SetHeader("Subject", "Inquiry Notification")
// 	mailer.SetBody("text/html", body)

// 	dialer := gomail.NewDialer(mailSmtpHost, mailSmtpPort, mailSmtpUsername, mailSmtpPassword)
// 	err := dialer.DialAndSend(mailer)
// 	if err != nil {
// 		log.Error().Err(err).Msg("consumer::InquiryNotificationHandler::Error while sending email")
// 		return err
// 	}

// 	return nil
// }
