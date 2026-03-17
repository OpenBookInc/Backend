package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/openbook/app-server/internal/auth"
	"github.com/openbook/shared/utils"
)

type submitOrderLeg struct {
	MarketID utils.UUID `json:"market_id"`
	IsOver   bool       `json:"is_over"`
}

type submitOrderRequest struct {
	Quantity   json.RawMessage  `json:"quantity"`
	Portion    json.RawMessage  `json:"portion"`
	LineupLegs []submitOrderLeg `json:"lineup_legs"`
}

func SubmitOrder() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := auth.UserIDFromContext(r.Context())

		var req submitOrderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
			return
		}

		log.Printf("[submit-order] user=%s quantity=%s portion=%s legs=%d",
			userID, string(req.Quantity), string(req.Portion), len(req.LineupLegs))
		for i, leg := range req.LineupLegs {
			log.Printf("[submit-order]   leg[%d] market_id=%s is_over=%t", i, leg.MarketID, leg.IsOver)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "received"})
	}
}
