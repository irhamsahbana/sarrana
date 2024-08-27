package websocket

import (
	"codebase-app/internal/adapter"
	"codebase-app/pkg/errmsg"
	"context"
	"net/http"
	"time"

	"github.com/goccy/go-json"
	"github.com/gorilla/websocket"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func GroupChat(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	roomId := r.URL.Query().Get("room_id")
	if roomId == "" {
		w.WriteHeader(http.StatusBadRequest)
		resp := `
			{
				"success": false,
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

	type User struct {
		UserId    string `json:"user_id"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Role      string `json:"role"`
	}

	var (
		db   = adapter.Adapters.CrownersPostgres
		user User
	)
	user.UserId = userId
	user.Role = role

	query := `SELECT first_name, last_name FROM users WHERE id = ?`
	err := db.QueryRowxContext(r.Context(), db.Rebind(query), userId).Scan(&user.FirstName, &user.LastName)
	if err != nil {
		log.Error().Err(err).Any("user_id", userId).Msg("Error while getting user")
		return
	}

	// TODO: check if the user is a member of the room
	// the user must interest to the crowner, check in crowners_users_interests table
	// or the user is rsvp to the crowner [with listing_type = 1 which is events], check in crowners_event_rsvps table
	type IsMember struct {
		Name     string  `db:"name"`
		Pic      *string `db:"profile_picture_url"`
		IsMember int     `db:"is_member"`
	}

	query = `
		SELECT
			CASE
				WHEN EXISTS (SELECT 1 FROM crowners_users_interests ci WHERE ci.crowner_id = ? AND ci.user_id = ?) THEN 1
				WHEN EXISTS (SELECT 1 FROM crowners_event_rsvps cr WHERE cr.crowner_id = ? AND cr.user_id = ?) THEN 1
				ELSE 0
			END AS is_member,
			CONCAT_WS(' ', u.first_name, u.last_name) AS name,
			ud.profile_picture_url
		FROM
			users u
		LEFT JOIN
			user_details ud ON u.id = ud.user_id
		WHERE
			u.id = ?
	`

	var isMember IsMember
	err = db.GetContext(r.Context(), &isMember, db.Rebind(query), roomId, userId, roomId, userId, userId)
	if err != nil {
		log.Error().Err(err).Any("user_id", userId).Msg("Error while checking user membership")
		w.WriteHeader(http.StatusInternalServerError)
		resp := `
			{
				"success": false,
				"message": "Error while checking user membership",
				"data": null
			}
		`
		w.Write([]byte(resp))
		return
	}

	if isMember.IsMember == 0 {
		w.WriteHeader(http.StatusForbidden)
		resp := `
			{
				"success": false,
				"message": "You are not interested or rsvp to this crowner",
				"data": null
			}
		`
		w.Write([]byte(resp))
		return
	}

	ServeWs(rooms, roomId, user.UserId, user.Role, isMember.Name, isMember.Pic, w, r)
}

func ServeWs(rooms map[string]*Hub, roomId, userId, role, name string, pic *string, w http.ResponseWriter, r *http.Request) {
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

	client := &Client{
		conn: conn,
		send: make(chan []byte, 256),
		room: room,
		id:   userId,
		role: role,
		name: name,
		pic:  pic,
	}
	room.register <- client

	client.room.broadcast <- []byte(`
		{
			"event": "chat-group-user-join",
			"data": {
				"user_id": "` + userId + `",
				"name": "` + name + `",
				"message": "joined the chat"
			}
		}
	`)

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

	var (
		v  = adapter.Adapters.Validator
		db = adapter.Adapters.CrownersPostgres
	)

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			log.Error().Err(err).Any("user_id", c.id).Msg("Error while reading message")
			break
		}

		// unmarshal the message to Event struct, so we can validate the event type
		var event Event
		err = json.Unmarshal(message, &event)
		if err != nil {
			log.Error().Err(err).Any("user_id", c.id).Msg("Error while unmarshalling message")
			c.send <- []byte(ERROR_PARSE_MSG)
			continue
		}

		// validate the event type, if it's invalid, send an error message to the client
		err = v.Validate(&event)
		_, errs := errmsg.Errors(err, &event)

		if err != nil {
			log.Error().Err(err).Any("user_id", c.id).Msg("Error while validating message")
			// marshal the invalid event to json
			invalidStructure := EventInvalid{
				Event:   VALIDATION_ERROR,
				Message: VALIDATION_ERROR_MESSAGE,
				Errors:  errs,
			}

			invalidStructureBytes, err := json.Marshal(&invalidStructure)
			if err != nil {
				log.Error().Err(err).Any("user_id", c.id).Msg("Error while marshalling invalid event")
				c.send <- []byte(ERROR_PARSE_MSG)
				continue
			}

			c.send <- invalidStructureBytes
			continue
		}

		switch event.Event {
		case PING:
			c.send <- []byte(`{"event": "pong"}`)
		case CHAT_GROUP_USER_SEND_MSG:
			var payload EventUserSendMessage
			err = json.Unmarshal(message, &payload)
			if err != nil {
				log.Error().Err(err).Any("user_id", c.id).Msg("Error while unmarshalling message")
				c.send <- []byte(ERROR_PARSE_MSG)
				continue
			}

			err = v.Validate(&payload)
			_, errs = errmsg.Errors(err, &payload)
			if err != nil {
				log.Error().Err(err).Any("user_id", c.id).Msg("Error while validating message")
				invalidStructure := EventInvalid{
					Event:   VALIDATION_ERROR,
					Message: VALIDATION_ERROR_MESSAGE,
					Errors:  errs,
				}

				invalidStructureBytes, err := json.Marshal(&invalidStructure)
				if err != nil {
					log.Error().Err(err).Any("user_id", c.id).Msg("Error while marshalling invalid event")
					c.send <- []byte(ERROR_PARSE_MSG)
					continue
				}

				c.send <- invalidStructureBytes
				continue
			}

			// send the message to the room
			var msgTobeSent = EventUserReceivedMessage{
				Event: Event{
					Event: CHAT_GROUP_USER_RECV_MSG,
				},
				Data: Message{
					Id:        ulid.Make().String(),
					UserId:    c.id,
					Name:      c.name,
					Pic:       c.pic,
					Message:   payload.Data.Message,
					CreatedAt: time.Now().UTC(),
				},
			}

			msgBytes, err := json.Marshal(&msgTobeSent)
			if err != nil {
				log.Error().Err(err).Any("user_id", c.id).Msg("Error while marshalling message")
				c.send <- []byte(ERROR_PARSE_MSG)
				continue
			}

			// TODO: save the message to the database
			query := `INSERT INTO group_messages (id, crowner_id, sender_user_id, message, created_at) VALUES (?, ?, ?, ?, ?)`
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			_, err = db.ExecContext(ctx, db.Rebind(query),
				msgTobeSent.Data.Id, c.room.roomId, c.id, msgTobeSent.Data.Message, msgTobeSent.Data.CreatedAt)
			if err != nil {
				log.Error().Err(err).Any("user_id", c.id).Msg("Error while saving message")
				c.send <- []byte(ERROR_SAVE_MSG)
				continue
			}

			c.room.broadcast <- msgBytes
		}
	}
}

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
