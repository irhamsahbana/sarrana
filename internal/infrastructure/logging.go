package infrastructure

import (
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gopkg.in/natefinch/lumberjack.v2"
)

// InitializeLogger will set logging format.
func InitializeLogger(stage string, filename string) {
	var (
		lumberjackLogger = &lumberjack.Logger{
			MaxSize:    10, // megabytes
			MaxBackups: 3,
			MaxAge:     28, // days
			Filename:   "logs/" + filename,
		}
		writers = []io.Writer{zerolog.ConsoleWriter{Out: os.Stderr}, lumberjackLogger}
		mw      = io.MultiWriter(writers...)
	)

	var logger zerolog.Logger
	if stage == "production" {
		logger = zerolog.New(os.Stdout).With().Timestamp().Caller().Logger()
	} else {
		logger = zerolog.New(mw).With().Timestamp().Caller().Logger()
	}
	log.Logger = logger

	q := make(chan os.Signal, 1)
	c := make(chan os.Signal, 1)
	signal.Notify(q, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGINT, os.Interrupt)
	signal.Notify(c, syscall.SIGHUP)
	go func() {
		for {
			<-q
			lumberjackLogger.Close()
			log.Info().Msg("Closing logs ...")
		}
	}()
	go func() {
		for {
			<-c
			if err := lumberjackLogger.Rotate(); err != nil {
				log.Error().Err(err).Msg("Error while rotating logs")
			}
			log.Info().Msg("Rotating logs ...")
		}
	}()

}
