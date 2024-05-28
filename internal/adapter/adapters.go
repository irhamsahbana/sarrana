package adapter

import (
	"fmt"
	"strings"

	// import "codebase-app/internal/pkg/validator"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gofiber/fiber/v2"
	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
)

var (
	Adapters *Adapter
)

type Option func(adapter *Adapter)

type ValidatorInterface interface {
	Validate(i any) error
}

type Adapter struct {
	RestServer               *fiber.App
	CrownersPostgres         *sqlx.DB
	Validator                ValidatorInterface // *validator.Validator
	EmailPublisher           jetstream.Publisher
	ExcelProductPublisher    jetstream.Publisher
	EmailConsumerNats        jetstream.Consumer
	EmailConsumerCtxNats     jetstream.ConsumeContext
	ExcelProductConsumerNats jetstream.Consumer
	ExcelProductCtxNats      jetstream.ConsumeContext
	ExcelProductStorage      *s3.Client
}

func (a *Adapter) Sync(opts ...Option) {
	for o := range opts {
		opt := opts[o]
		opt(a)
	}
}

func (a *Adapter) Unsync() error {
	var errs []string

	if a.RestServer != nil {
		if err := a.RestServer.Shutdown(); err != nil {
			errs = append(errs, err.Error())
		}
		log.Info().Msg("Rest server disconnected")
	}

	if a.CrownersPostgres != nil {
		if err := a.CrownersPostgres.Close(); err != nil {
			errs = append(errs, err.Error())
		}
		log.Info().Msg("Crowners Postgres disconnected")
	}

	if a.EmailConsumerNats != nil || a.EmailConsumerCtxNats != nil {
		consumerCtx := a.EmailConsumerCtxNats
		consumerCtx.Stop()
		log.Info().Msg("Email NATS consumer disconnected")
	}

	if a.ExcelProductConsumerNats != nil || a.ExcelProductCtxNats != nil {
		consumerCtx := a.ExcelProductCtxNats
		consumerCtx.Stop()
		log.Info().Msg("Excel Product NATS consumer disconnected")
	}

	if len(errs) > 0 {
		err := fmt.Errorf(strings.Join(errs, "\n"))
		log.Error().Msgf("Error while disconnecting adapters: %v", err)
		return err
	}

	return nil
}
