package websocket

import (
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	log.Info().Msg("Websocket handler")
	w.Header().Set("Content-Type", "application/json")

	roomId := r.URL.Query().Get("room_id")
	if roomId == "" {
		w.WriteHeader(http.StatusBadRequest)
		resp := `
			{
				"succes": false,
				"message": "Room id is required",
				"data": null
			}
		`
		_, err := w.Write([]byte(resp))
		if err != nil {
			log.Error().Err(err).Msg("Error while writing response")
			return
		}
		return
	}

	ServeWs(rooms, roomId, w, r)
}

func ServeWs(rooms map[string]*Hub, roomId string, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Error().Err(err).Msg("Error while upgrading connection")
		return
	}

	room, exists := rooms[roomId]
	if !exists {
		room = NewHub(roomId)
		rooms[roomId] = room
		go room.Run(rooms)
	}

	claims, ok := r.Context().Value("claims").(map[string]any)
	if !ok {
		log.Error().Msg("Error while getting claims")
		return
	}

	userId, ok := claims["user_id"].(string)
	if !ok {
		log.Error().Msg("Error while getting user_id")
		return
	}

	role, ok := claims["role"].(string)
	if !ok {
		log.Error().Msg("Error while getting role")
		return
	}

	client := &Client{conn: conn, send: make(chan []byte, 256), room: room, id: userId, role: role}
	room.register <- client

	// Start reading and writing to the client
	go client.writePump()
	go client.readPump()
}

// readPump reads messages from the WebSocket connection
func (c *Client) readPump() {
	defer func() {
		log.Info().Msg("Closing connection")
		c.room.unregister <- c
		err := c.conn.Close()
		if err != nil {
			log.Error().Err(err).Msg("Error while closing connection")
		}
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			log.Error().Err(err).Any("user_id", c.id).Any("role", c.role).Msg("Error while reading message")
			break
		}
		c.room.broadcast <- message
	}
}

// writePump writes messages to the WebSocket connection
func (c *Client) writePump() {
	for message := range c.send {
		err := c.conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Error().Err(err).Any("user_id", c.id).Any("role", c.role).Msg("Error while writing message")
			break
		}
	}
}
