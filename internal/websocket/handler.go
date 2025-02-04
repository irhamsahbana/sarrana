package websocket

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/websocket/entity"
	"context"
	"net/http"

	"github.com/rs/zerolog/log"
)

func Websocket(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	wsType := r.URL.Query().Get("type")
	if wsType == "" {
		w.WriteHeader(http.StatusBadRequest)
		resp := `{"success": false, "message": "Type is required", "data": null}`
		_, err := w.Write([]byte(resp))
		if err != nil {
			log.Error().Err(err).Msg("Error while writing response")
			return
		}
		return
	}

	switch wsType {
	case "chat-groups":
		chatGroupOld(w, r)
	case "direct-messages":
		directMessage(w, r)
	default:
		w.WriteHeader(http.StatusBadRequest)
		resp := `{"success": false, "message": "Invalid type", "data": null}`
		_, err := w.Write([]byte(resp))
		if err != nil {
			log.Error().Err(err).Msg("Error while writing response")
			return
		}
	}

}

func directMessage(w http.ResponseWriter, r *http.Request) {
	roomId := r.URL.Query().Get("room_id")
	if roomId == "" {
		w.WriteHeader(http.StatusBadRequest)
		resp := `{"success": false, "message": "Room id is required", "data": null}`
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

	user, err := queryUser(r.Context(), roomId, userId)
	if err != nil {
		log.Error().Err(err).Msg("Error while querying user")
		return
	}

	ServeDirectMessage(w, r, rooms, user)
}

func queryUser(ctx context.Context, roomId, userId string) (entity.DCUser, error) {
	var db = adapter.Adapters.CrownersPostgres
	queryUser := `
		WITH user_room AS (
			SELECT
				dc.id
			FROM
				direct_conversations dc
			WHERE
				dc.id = ?
				AND (
					dc.first_party_id = (SELECT id from businesses WHERE user_id = ? LIMIT 1)
					OR dc.second_party_id = (SELECT id from businesses WHERE user_id = ? LIMIT 1)
				)
		)
		SELECT
			CASE
				WHEN u.username IS NOT NULL THEN u.username
				ELSE b.name
			END AS name,
			b.image_url,
			r.name AS role,
			CASE
				WHEN ur.id IS NOT NULL THEN true
				ELSE false
			END AS is_room_member,
			ur.id AS room_id
		FROM businesses b
		JOIN users u ON b.user_id = u.id
		JOIN roles r ON u.role_id = r.id
		LEFT JOIN user_room ur ON TRUE  -- Menghubungkan user_room agar room_id tetap ada walaupun tidak ditemukan
		WHERE u.id = ?
		AND u.deleted_at IS NULL
	`
	args := []any{roomId, userId, userId, userId}

	var user entity.DCUser
	user.Id = userId
	err := db.GetContext(ctx, &user, db.Rebind(queryUser), args...)
	if err != nil {
		log.Error().Err(err).Any("user_id", userId).Msg("Error while getting user")
		return user, err
	}

	return user, nil
}

func ServeDirectMessage(
	w http.ResponseWriter,
	r *http.Request,
	rooms map[string]*Hub,
	user entity.DCUser,
) {
	if user.RoomId == nil {
		w.WriteHeader(http.StatusForbidden)
		resp := `
			{
				"success": false,
				"message": "You are not allowed to start a conversation",
				"data": null
			}
		`
		w.Write([]byte(resp))
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Error().Err(err).Msg("Error while upgrading connection")
		return
	}

	room, exists := rooms[*user.RoomId]
	if !exists {
		room = NewHub(*user.RoomId)
		rooms[*user.RoomId] = room
		go room.Run(rooms)
	}

	client := &Client{
		conn: conn,
		send: make(chan []byte, 256),
		room: room,
		id:   user.Id,
		role: user.Role,
		name: user.Name,
		pic:  user.ImageUrl,
	}
	room.register <- client

	go client.writePump()
	go client.readPump()
}
