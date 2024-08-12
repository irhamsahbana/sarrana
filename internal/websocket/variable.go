package websocket

import (
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// allowedOrigin := []string{"localhost", "127.0.0.1", "localhost:8080", "dev.crowner.ca"}
		// for _, origin := range allowedOrigin {
		// 	if origin == r.Host {
		// 		return true
		// 	}
		// }

		// return false
		return true
	},
}

// rooms stores all active rooms
var rooms = make(map[string]*Hub)
