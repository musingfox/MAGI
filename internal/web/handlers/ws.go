package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	// Allow all origins for API use; restrict in production if needed.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// StreamEvaluation handles GET /api/v1/evaluations/{id}/ws.
// It upgrades the connection to WebSocket and streams job events until completion.
func (h *Handler) StreamEvaluation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	ch, unsub := h.store.Subscribe(id)
	if ch == nil {
		writeError(w, http.StatusNotFound, "evaluation not found")
		return
	}
	defer unsub()

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		// Upgrade failure is already written to w by the upgrader
		return
	}
	defer conn.Close()

	// Pump events to the WebSocket until the channel is closed or the client disconnects.
	for event := range ch {
		b, err := json.Marshal(event)
		if err != nil {
			continue
		}
		if err := conn.WriteMessage(websocket.TextMessage, b); err != nil {
			return
		}
		// Stop streaming once the evaluation is terminal.
		switch event.Type {
		case "complete", "error", "cancelled":
			return
		}
	}
}
