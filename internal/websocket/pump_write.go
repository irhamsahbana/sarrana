package websocket

import (
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

// writePump writes messages to the WebSocket connection
func (c *Client) writePump() {
	for message := range c.send {
		err := c.conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			log.Error().Err(err).Any("user_id", c.id).Msg("Error while writing message")
			break
		}
	}
}
