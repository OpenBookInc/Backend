package handler

import (
	"encoding/json"
	"net/http"

	"github.com/openbook/app-server/internal/ws"
)

// PublishRFQ returns a handler that broadcasts a request-for-quote to all
// WebSocket clients subscribed to the request_for_quote channel.
func PublishRFQ(hub *ws.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req ws.RFQData
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
			return
		}

		msg := ws.ServerMessage{
			Channel: ws.ChannelRequestForQuote,
			Type:    "rfq",
			Data:    req,
		}
		raw, err := json.Marshal(msg)
		if err != nil {
			http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
			return
		}

		hub.SendToChannel(ws.ChannelRequestForQuote, raw)
		w.WriteHeader(http.StatusAccepted)
	}
}
