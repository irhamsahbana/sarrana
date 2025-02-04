package websocket

import (
	"codebase-app/internal/adapter"
	"net/http"

	"github.com/rs/zerolog/log"
)

func chatGroupOld(w http.ResponseWriter, r *http.Request) {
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

	ServeWsChatGroup(rooms, roomId, user.UserId, user.Role, isMember.Name, isMember.Pic, w, r)
}

func ServeWsChatGroup(rooms map[string]*Hub, roomId, userId, role, name string, pic *string, w http.ResponseWriter, r *http.Request) {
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
