package websocket

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/websocket/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"time"

	"github.com/goccy/go-json"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

// readPump reads messages from the WebSocket connection
func (c *Client) readPump() {
	defer c.closeConnection()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			log.Error().Err(err).Any("payload", c).Msg("Error while reading message")
			break
		}

		c.processMessage(message)
	}
}

// closeConnection handles cleanup when the connection is closed
func (c *Client) closeConnection() {
	log.Info().Msg("Closing connection")
	c.room.unregister <- c
	if err := c.conn.Close(); err != nil {
		log.Error().Err(err).Msg("Error while closing connection")
	}
}

// processMessage handles the received WebSocket message
func (c *Client) processMessage(message []byte) {
	var event entity.Event
	if err := json.Unmarshal(message, &event); err != nil {
		c.handleParseError(err)
		return
	}

	if err := validateEvent(&event); err != nil {
		c.handleValidationError(err, &event)
		return
	}

	switch event.Event {
	case entity.PING:
		c.send <- []byte(`{"event": "pong"}`)
	case entity.CHAT_GROUP_USER_SEND_MSG:
		c.handleGroupMessage(message)
	case entity.DIRECT_MESSAGE_SENT:
		c.handleDirectMessage(message)
	}
}

// handleGroupMessage processes a group chat message
func (c *Client) handleGroupMessage(message []byte) {
	var payload entity.EventUserSendMessage
	if err := json.Unmarshal(message, &payload); err != nil {
		c.handleParseError(err)
		return
	}

	if err := validateEvent(&payload); err != nil {
		c.handleValidationError(err, &payload)
		return
	}

	msgTobeSent := createChatMessage(entity.CHAT_GROUP_USER_RECV_MSG, c, payload.Data.Message)

	if err := saveGroupMessageToDB(c, msgTobeSent.Data); err != nil {
		c.send <- []byte(entity.ERROR_SAVE_MSG)
		return
	}

	c.room.broadcast <- msgTobeSent.ToJSON()
}

// handleDirectMessage processes a direct message
func (c *Client) handleDirectMessage(message []byte) {
	var payload entity.EventUserSendMessage
	if err := json.Unmarshal(message, &payload); err != nil {
		c.handleParseError(err)
		return
	}

	if err := validateEvent(&payload); err != nil {
		c.handleValidationError(err, &payload)
		return
	}

	msgTobeSent := createChatMessage(entity.DIRECT_MESSAGE_RECV, c, payload.Data.Message)

	if err := saveDirectMessageToDB(c, msgTobeSent.Data); err != nil {
		c.send <- []byte(entity.ERROR_SAVE_MSG)
		return
	}

	c.room.broadcast <- msgTobeSent.ToJSON()
}

// saveGroupMessageToDB stores a group message in the database
func saveGroupMessageToDB(c *Client, msg entity.Message) error {
	query := `INSERT INTO group_messages (id, crowner_id, sender_user_id, message, created_at) VALUES (?, ?, ?, ?, ?)`
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_, err := adapter.Adapters.CrownersPostgres.ExecContext(ctx, adapter.Adapters.CrownersPostgres.Rebind(query),
		msg.Id, c.room.roomId, c.id, msg.Message, msg.CreatedAt)
	if err != nil {
		log.Error().Err(err).Any("payload", c).Msg("Error while saving message")
	}
	return err
}

// saveDirectMessageToDB stores a direct message in the database
func saveDirectMessageToDB(c *Client, msg entity.Message) error {
	query := `
	INSERT INTO direct_conversation_messages (
		id, conversation_id, sender_id, message
	) VALUES (?, ?, (SELECT id FROM businesses WHERE user_id = ?), ?)
	`

	tx, err := adapter.Adapters.CrownersPostgres.Begin()
	if err != nil {
		log.Error().Err(err).Any("payload", c).Msg("Error while starting transaction")
		return err
	}
	defer tx.Rollback()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_, err = tx.ExecContext(ctx, adapter.Adapters.CrownersPostgres.Rebind(query),
		msg.Id, c.room.roomId, c.id, msg.Message)
	if err != nil {
		log.Error().Err(err).Any("payload", c).Msg("Error while saving message")
		return err
	}

	// update direct_conversation_unread_messages
	query = `
		WITH upsert AS (
			UPDATE
				direct_conversation_unread_messages
			SET
				unread_count = unread_count + 1
			WHERE
				conversation_id = ?
				AND business_id != (SELECT id FROM businesses WHERE user_id = ?)
			RETURNING id
		),
		partner_chat AS (
			SELECT
				CASE
					WHEN dc.first_party_id = (SELECT id FROM businesses WHERE user_id = ?) THEN dc.second_party_id
					ELSE dc.first_party_id
				END AS business_id
			FROM
				direct_conversations dc
			WHERE
				dc.id = ?
		),
		read_messages AS (
			UPDATE
				direct_conversation_unread_messages
			SET
				unread_count = 0
			WHERE
				conversation_id = ?
				AND business_id = (SELECT id FROM businesses WHERE user_id = ?)
		)
		INSERT INTO direct_conversation_unread_messages (id, conversation_id, business_id, unread_count)
		SELECT ?, ?, (SELECT business_id FROM partner_chat), 1
		WHERE NOT EXISTS (SELECT * FROM upsert)
	`

	_, err = tx.ExecContext(ctx, adapter.Adapters.CrownersPostgres.Rebind(query),
		c.room.roomId, c.id,
		c.id, c.room.roomId,
		c.room.roomId, c.id,
		ulid.Make().String(), c.room.roomId,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", c).Msg("Error while saving message")
		return err
	}

	if err = tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", c).Msg("Error while committing transaction")
	}
	return err
}

// createChatMessage constructs a message struct
func createChatMessage(eventType string, c *Client, message string) entity.EventUserReceivedMessage {
	return entity.EventUserReceivedMessage{
		Event: entity.Event{
			Event: eventType,
		},
		Data: entity.Message{
			Id:         ulid.Make().String(),
			UserId:     c.id,
			BusinessId: c.businessId,
			Name:       c.name,
			Pic:        c.pic,
			Message:    message,
			CreatedAt:  time.Now().UTC(),
		},
	}
}

// validateEvent validates an event payload
func validateEvent(event interface{}) error {
	v := adapter.Adapters.Validator
	return v.Validate(event)
}

// handleParseError logs and responds to JSON parsing errors
func (c *Client) handleParseError(err error) {
	log.Error().Err(err).Any("payload", c).Msg("Error while unmarshalling message")
	c.send <- []byte(entity.ERROR_PARSE_MSG)
}

// handleValidationError logs and responds to validation errors
func (c *Client) handleValidationError(err error, event interface{}) {
	log.Error().Err(err).Any("payload", []any{c, event}).Msg("Error while validating message")

	_, errs := errmsg.Errors[error](err)
	invalidStructure := entity.EventInvalid{
		Event:   entity.VALIDATION_ERROR,
		Message: entity.VALIDATION_ERROR_MESSAGE,
		Errors:  errs,
	}

	invalidStructureBytes, err := json.Marshal(&invalidStructure)
	if err != nil {
		log.Error().Err(err).Any("payload", c).Msg("Error while marshalling invalid event")
		c.send <- []byte(entity.ERROR_PARSE_MSG)
		return
	}

	c.send <- invalidStructureBytes
}

// ======= old code =======
// // readPump reads messages from the WebSocket connection
// func (c *Client) readPump() {
// 	defer func() {
// 		log.Info().Msg("Closing connection")
// 		c.room.unregister <- c
// 		err := c.conn.Close()
// 		if err != nil {
// 			log.Error().Err(err).Msg("Error while closing connection")
// 		}
// 	}()

// 	var (
// 		v  = adapter.Adapters.Validator
// 		db = adapter.Adapters.CrownersPostgres
// 	)

// 	for {
// 		_, message, err := c.conn.ReadMessage()
// 		if err != nil {
// 			log.Error().Err(err).Any("user_id", c.id).Msg("Error while reading message")
// 			break
// 		}

// 		// unmarshal the message to Event struct, so we can validate the event type
// 		var event entity.Event
// 		err = json.Unmarshal(message, &event)
// 		if err != nil {
// 			log.Error().Err(err).Any("user_id", c.id).Msg("Error while unmarshalling message")
// 			c.send <- []byte(entity.ERROR_PARSE_MSG)
// 			continue
// 		}

// 		// validate the event type, if it's invalid, send an error message to the client
// 		err = v.Validate(&event)
// 		_, errs := errmsg.Errors(err, &event)

// 		if err != nil {
// 			log.Error().Err(err).Any("user_id", c.id).Msg("Error while validating message")
// 			// marshal the invalid event to json
// 			invalidStructure := entity.EventInvalid{
// 				Event:   entity.VALIDATION_ERROR,
// 				Message: entity.VALIDATION_ERROR_MESSAGE,
// 				Errors:  errs,
// 			}

// 			invalidStructureBytes, err := json.Marshal(&invalidStructure)
// 			if err != nil {
// 				log.Error().Err(err).Any("user_id", c.id).Msg("Error while marshalling invalid event")
// 				c.send <- []byte(entity.ERROR_PARSE_MSG)
// 				continue
// 			}

// 			c.send <- invalidStructureBytes
// 			continue
// 		}

// 		switch event.Event {
// 		case entity.PING:
// 			c.send <- []byte(`{"event": "pong"}`)
// 		case entity.CHAT_GROUP_USER_SEND_MSG:
// 			var payload entity.EventUserSendMessage
// 			err = json.Unmarshal(message, &payload)
// 			if err != nil {
// 				log.Error().Err(err).Any("user_id", c.id).Msg("Error while unmarshalling message")
// 				c.send <- []byte(entity.ERROR_PARSE_MSG)
// 				continue
// 			}

// 			err = v.Validate(&payload)
// 			_, errs = errmsg.Errors(err, &payload)
// 			if err != nil {
// 				log.Error().Err(err).Any("user_id", c.id).Msg("Error while validating message")
// 				invalidStructure := entity.EventInvalid{
// 					Event:   entity.VALIDATION_ERROR,
// 					Message: entity.VALIDATION_ERROR_MESSAGE,
// 					Errors:  errs,
// 				}

// 				invalidStructureBytes, err := json.Marshal(&invalidStructure)
// 				if err != nil {
// 					log.Error().Err(err).Any("user_id", c.id).Msg("Error while marshalling invalid event")
// 					c.send <- []byte(entity.ERROR_PARSE_MSG)
// 					continue
// 				}

// 				c.send <- invalidStructureBytes
// 				continue
// 			}

// 			// send the message to the room
// 			var msgTobeSent = entity.EventUserReceivedMessage{
// 				Event: entity.Event{
// 					Event: entity.CHAT_GROUP_USER_RECV_MSG,
// 				},
// 				Data: entity.Message{
// 					Id:        ulid.Make().String(),
// 					UserId:    c.id,
// 					Name:      c.name,
// 					Pic:       c.pic,
// 					Message:   payload.Data.Message,
// 					CreatedAt: time.Now().UTC(),
// 				},
// 			}

// 			msgBytes, err := json.Marshal(&msgTobeSent)
// 			if err != nil {
// 				log.Error().Err(err).Any("user_id", c.id).Msg("Error while marshalling message")
// 				c.send <- []byte(entity.ERROR_PARSE_MSG)
// 				continue
// 			}

// 			// TODO: save the message to the database
// 			query := `INSERT INTO group_messages (id, crowner_id, sender_user_id, message, created_at) VALUES (?, ?, ?, ?, ?)`
// 			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
// 			defer cancel()
// 			_, err = db.ExecContext(ctx, db.Rebind(query),
// 				msgTobeSent.Data.Id, c.room.roomId, c.id, msgTobeSent.Data.Message, msgTobeSent.Data.CreatedAt)
// 			if err != nil {
// 				log.Error().Err(err).Any("user_id", c.id).Msg("Error while saving message")
// 				c.send <- []byte(entity.ERROR_SAVE_MSG)
// 				continue
// 			}

// 			c.room.broadcast <- msgBytes
// 		case entity.DIRECT_MESSAGE_SENT:
// 			var payload entity.EventUserSendMessage
// 			err = json.Unmarshal(message, &payload)
// 			if err != nil {
// 				log.Error().Err(err).Any("user_id", c.id).Msg("Error while unmarshalling message")
// 				c.send <- []byte(entity.ERROR_PARSE_MSG)
// 				continue
// 			}

// 			err = v.Validate(&payload)
// 			_, errs = errmsg.Errors(err, &payload)
// 			if err != nil {
// 				log.Error().Err(err).Any("user_id", c.id).Msg("Error while validating message")
// 				invalidStructure := entity.EventInvalid{
// 					Event:   entity.VALIDATION_ERROR,
// 					Message: entity.VALIDATION_ERROR_MESSAGE,
// 					Errors:  errs,
// 				}

// 				invalidStructureBytes, err := json.Marshal(&invalidStructure)
// 				if err != nil {
// 					log.Error().Err(err).Any("user_id", c.id).Msg("Error while marshalling invalid event")
// 					c.send <- []byte(entity.ERROR_PARSE_MSG)
// 					continue
// 				}

// 				c.send <- invalidStructureBytes
// 				continue
// 			}

// 			// id
// 			id := ulid.Make().String()
// 			// send the message to the room
// 			var msgTobeSent = entity.EventUserReceivedMessage{
// 				Event: entity.Event{
// 					Event: entity.DIRECT_MESSAGE_RECV,
// 				},
// 				Data: entity.Message{
// 					Id:        id,
// 					UserId:    c.id,
// 					Name:      c.name,
// 					Pic:       c.pic,
// 					Message:   payload.Data.Message,
// 					CreatedAt: time.Now().UTC(),
// 				},
// 			}

// 			msgBytes, err := json.Marshal(&msgTobeSent)
// 			if err != nil {
// 				log.Error().Err(err).Any("user_id", c.id).Msg("Error while marshalling message")
// 				c.send <- []byte(entity.ERROR_PARSE_MSG)
// 				continue
// 			}

// 			// TODO: save the message to the database
// 			query := `
// 			INSERT INTO direct_conversation_messages (
// 				id,
// 				conversation_id,
// 				sender_id,
// 				message
// 			) VALUES (
// 			 	?, ?,
// 			 	(SELECT id FROM businesses WHERE user_id = ?),
// 				?
// 			)
// 			`

// 			tx, err := db.Begin()
// 			if err != nil {
// 				log.Error().Err(err).Any("user_id", c.id).Msg("Error while starting transaction")
// 				c.send <- []byte(entity.ERROR_SAVE_MSG)
// 				continue
// 			}
// 			defer tx.Rollback()

// 			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
// 			defer cancel()

// 			_, err = tx.ExecContext(ctx, db.Rebind(query),
// 				id, c.room.roomId, c.id, payload.Data.Message)
// 			if err != nil {
// 				log.Error().Err(err).Any("user_id", c.id).Msg("Error while saving message")
// 				c.send <- []byte(entity.ERROR_SAVE_MSG)
// 				continue
// 			}

// 			err = tx.Commit()
// 			if err != nil {
// 				log.Error().Err(err).Any("user_id", c.id).Msg("Error while committing transaction")
// 				c.send <- []byte(entity.ERROR_SAVE_MSG)
// 				continue
// 			}

// 			c.room.broadcast <- msgBytes
// 		}
// 	}
// }
