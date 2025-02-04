package cmd

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure"
	"codebase-app/internal/infrastructure/config"
	"codebase-app/internal/middleware"
	"codebase-app/internal/websocket"
	"codebase-app/pkg/validator"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func RunWebsocket(cmd *flag.FlagSet, args []string) {
	var (
		envs       = config.Envs
		flagWsPort = cmd.String("port", "4000", "Websocket port")
		WS_PORT    string
	)

	logLevel, err := zerolog.ParseLevel(envs.App.LogLevel)
	if err != nil {
		logLevel = zerolog.InfoLevel
	}

	if err := cmd.Parse(args); err != nil {
		log.Fatal().Err(err).Msg("Error while parsing flags")
	}

	if envs.App.WSPort != "" {
		WS_PORT = envs.App.WSPort
	} else {
		WS_PORT = *flagWsPort
	}

	server := &http.Server{
		Addr: ":" + WS_PORT,
	}

	adapter.Adapters.Sync(
		adapter.WithVenamonGolog(),
		adapter.WithValidator(validator.NewValidator()),
		adapter.WithWebsocketServer(server),
		adapter.WithCrownersPostgres(),
	)

	infrastructure.InitializeLogger(envs.App.Environtment, "ws.log", logLevel)

	quit := make(chan os.Signal, 1)

	go func() {
		log.Info().Msgf("Websocket server is running on port %s", WS_PORT)

		http.Handle("/ws", websocket.Middleware(http.HandlerFunc(websocket.Websocket), middleware.AuthWs))
		err := server.ListenAndServe()
		if err != nil {
			if err == http.ErrServerClosed {
				log.Info().Msg("Websocket server is gracefully stopped")
				return
			}
			log.Fatal().Err(err).Msg("Error while running websocket server")
		}
	}()

	shutdownSignals := []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGINT}
	if runtime.GOOS == "windows" {
		shutdownSignals = []os.Signal{os.Interrupt}
	}

	signal.Notify(quit, shutdownSignals...)
	<-quit
	log.Info().Msg("Websocket server is shutting down ...")

	err = adapter.Adapters.Unsync()
	if err != nil {
		log.Error().Err(err).Msg("Error while unsyncing adapter")
	}
}
