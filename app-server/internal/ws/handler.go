package ws

import (
	"log"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"

	"github.com/openbook/app-server/internal/auth"
	"github.com/openbook/app-server/internal/respond"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// TODO: restrict origins in production
		return true
	},
}

// HandleUpgrade returns an HTTP handler that upgrades the connection to WebSocket.
// Authentication is done via the "token" query parameter since WebSocket
// connections from iOS (URLSessionWebSocketTask) don't support custom headers
// on the upgrade request.
func HandleUpgrade(hub *Hub, keyFunc jwt.Keyfunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		if token == "" {
			respond.Error(w, http.StatusUnauthorized, "missing token query parameter")
			return
		}

		userID, err := auth.ValidateToken(token, keyFunc)
		if err != nil {
			respond.Error(w, http.StatusUnauthorized, "invalid token")
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("ws: upgrade error for user %s: %v", userID, err)
			return
		}

		client := newClient(hub, conn, userID)
		hub.register <- client

		go client.WritePump()
		go client.ReadPump()
	}
}
