package cmd

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure"
	"codebase-app/internal/infrastructure/config"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		allowedOrigin := []string{"localhost", "127.0.0.1", "localhost:8080"}

		log.Info().Msgf("Request origin: %s", r.Host)
		for _, origin := range allowedOrigin {
			if origin == r.Host {
				return true
			}
		}

		return false
	},
}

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
		adapter.WithWebsocketServer(server),
	)

	infrastructure.InitializeLogger(envs.App.Environtment, "ws.log", logLevel)

	quit := make(chan os.Signal, 1)

	go func() {
		http.HandleFunc("/ws", ws)
		log.Info().Msgf("Websocket server is running on port %s", WS_PORT)
		err := server.ListenAndServe()
		if err != nil {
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

	log.Info().Msg("Websocket server is gracefully stopped")
}

func ws(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Error().Err(err).Msg("Error while upgrading connection")
		return
	}
	defer conn.Close()

	for {
		mt, message, err := conn.ReadMessage()
		if err != nil {
			log.Error().Err(err).Msg("Error while reading message")
			break
		}

		log.Info().Msgf("Received message: %s", string(message))
		// reply message
		reply := "Your message: " + string(message)
		err = conn.WriteMessage(mt, []byte(reply))
		if err != nil {
			log.Error().Err(err).Msg("Error while writing message")
			break
		}
	}
}
