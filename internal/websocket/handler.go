package websocket

import (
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
