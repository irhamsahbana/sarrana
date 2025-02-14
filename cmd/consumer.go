package cmd

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure"
	"codebase-app/internal/infrastructure/config"
	"codebase-app/pkg/types/event"
	"flag"
	"os"
	"os/signal"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func RunConsumer(cmd *flag.FlagSet, args []string) {
	envs := config.Envs
	logLevel, err := zerolog.ParseLevel(envs.App.LogLevel)
	if err != nil {
		logLevel = zerolog.InfoLevel
	}

	var (
		emailConsumerCtx jetstream.ConsumeContext
	)

	adapter.Adapters.Sync(
		adapter.WithVenamonGolog(),
		adapter.WithEmailConsumerNats(emailConsumerCtx),
	)

	infrastructure.InitializeLogger(envs.App.Environtment, "consumer.log", logLevel)
	log.Info().Msg("Running consumer")

	EmailConsumer := adapter.Adapters.EmailConsumerNats

	// email consumer
	cctxEmail, err := EmailConsumer.Consume(func(msg jetstream.Msg) {
		switch msg.Subject() {
		case event.SubjectEmailVerification:
			EmailVerificationHandler(msg)
		case event.SubjectForgotPassword:
			ForgotPasswordHandler(msg)
		case event.SubjectEmailPayment:
			EmailPaymentHandler(msg)
		default:
		}
	})
	if err != nil {
		log.Fatal().Err(err).Msg("consumer::RunConsumer::Error while consuming message")
	}

	adapter.Adapters.EmailConsumerCtxNats = cctxEmail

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
