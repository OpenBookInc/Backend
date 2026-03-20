package handler

import (
	"encoding/json"
	"net/http"

	"github.com/openbook/app-server/internal/respond"
	"github.com/openbook/app-server/internal/validate"
	"github.com/openbook/app-server/internal/ws"
	"github.com/openbook/shared/utils"
)

type rfqLeg struct {
	MarketID utils.UUID `json:"market_id" validate:"required,uuid"`
	IsOver   bool       `json:"is_over"`
}

type rfqRequest struct {
	LineupLegs []rfqLeg `json:"lineup_legs" validate:"required,min=1,dive"`
}

// PublishRFQ returns a handler that broadcasts a request-for-quote to all
// WebSocket clients subscribed to the request_for_quote channel.
func PublishRFQ(hub *ws.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req rfqRequest
		if err := validate.DecodeAndValidate(r, &req); err != nil {
			respond.Error(w, http.StatusBadRequest, err.Error())
			return
		}

		legs := make([]ws.RFQLineupLeg, len(req.LineupLegs))
		for i, l := range req.LineupLegs {
			legs[i] = ws.RFQLineupLeg{MarketID: l.MarketID, IsOver: l.IsOver}
		}
		msg := ws.ServerMessage{
			Channel: ws.ChannelRequestForQuote,
			Type:    ws.MessageTypeRequestForQuote,
			Data:    ws.RFQData{LineupLegs: legs},
		}
		raw, err := json.Marshal(msg)
		if err != nil {
			respond.Error(w, http.StatusInternalServerError, "internal error")
			return
		}

		hub.SendToChannel(ws.ChannelRequestForQuote, raw)
		w.WriteHeader(http.StatusAccepted)
	}
}
