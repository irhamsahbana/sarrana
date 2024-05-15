package cmd

import (
	"bytes"
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure"
	"codebase-app/internal/repositories/event"
	"flag"
	"fmt"
	"html/template"
	"os"
	"os/signal"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
)

func RunConsumer(cmd *flag.FlagSet, args []string) {
	envs := infrastructure.Envs
	infrastructure.InitializeLogger(envs.App.Environtment, "consumer.log")

	log.Info().Msg("Running consumer")
	var (
		emailConsumerCtx jetstream.ConsumeContext
		excelProductCtx  jetstream.ConsumeContext
	)

	adapter.Adapters.Sync(
		adapter.WithEmailConsumerNats(emailConsumerCtx),
		adapter.WithExcelProductConsumerNats(excelProductCtx),
		adapter.WithVenatronicsPostgres(),
	)

	EmailConsumer := adapter.Adapters.EmailConsumerNats
	ExcelProductConsumer := adapter.Adapters.ExcelProductConsumerNats

	// email consumer
	cctxEmail, err := EmailConsumer.Consume(func(msg jetstream.Msg) {
		switch msg.Subject() {
		case event.SubjectEmailVerification:
			EmailVerificationHandler(msg)
		case event.SubjectEmailRegisterNotification:
			EmailRegisterNotificationHandler(msg)
		case event.SubjectPasswordReset:
			EmailPasswordResetHandler(msg)
		case event.SubjectInquiryNotification:
			EmailInquiryNotification(msg)
		case event.SubjectEmailNewsletter:
			EmailNewsletterHandler(msg)
		case event.SubjectExcelProductProcessing:
			ExcelProductProcessing(msg)
		default:
		}
	})
	if err != nil {
		log.Fatal().Err(err).Msg("consumer::RunConsumer::Error while consuming message")
	}

	// excel product consumer
	cctxExcel, err := ExcelProductConsumer.Consume(func(msg jetstream.Msg) {
		switch msg.Subject() {
		case event.SubjectExcelProductProcessing:
			ExcelProductProcessing(msg)
		default:
		}
	})
	if err != nil {
		log.Fatal().Err(err).Msg("consumer::RunConsumer::Error while consuming message")
	}

	adapter.Adapters.EmailConsumerCtxNats = cctxEmail
	adapter.Adapters.ExcelProductCtxNats = cctxExcel

	defer func() {
		if err := adapter.Adapters.Unsync(); err != nil {
			log.Fatal().Err(err).Msg("Error while closing database connection")
		}
	}()

	// gracefully shutdown the consumer
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Info().Msg("Consumer gracefully stopped")
}

func ParseTemplate(templateFileName string, data interface{}) (string, error) {
	t, err := template.ParseFiles(templateFileName)
	if err != nil {
		log.Error().Err(err).Msg("consumer::ParseTemplate::Error while parsing template file")
		return "", err
	}
	buf := new(bytes.Buffer)
	if err = t.Execute(buf, data); err != nil {
		fmt.Println(err)
		return "", err
	}
	return buf.String(), nil
}
