package cmd

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure/config"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog/log"
)

func RunCron(cmd *flag.FlagSet, args []string) {
	c := cron.New()
	cronSchedule := config.Envs.CronSchedule

	adapter.Adapters.Sync(
		adapter.WithCrownersPostgres(),
	)
	defer func() {
		if err := adapter.Adapters.Unsync(); err != nil {
			log.Fatal().Err(err).Msg("Error while closing database connection")
		}
	}()

	db := adapter.Adapters.CrownersPostgres

	// add cron job
	c.AddFunc(cronSchedule.ForListingReminder, cronListingReminder(db))

	c.Start()

	// signal to stop
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan
	log.Info().Msg("Shutting down gracefully ...")

	c.Stop()
	log.Info().Msg("Shutting down successfully")
}
