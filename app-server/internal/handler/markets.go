package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/openbook/app-server/internal/store"
	"github.com/openbook/shared/utils"
)

type marketsResponse struct {
	Markets []store.Market `json:"markets"`
}

func Markets(db *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		gameIdStr := chi.URLParam(r, "gameId")
		gameId, err := utils.ParseUUID(gameIdStr)
		if err != nil {
			http.Error(w, `{"error":"invalid gameId"}`, http.StatusBadRequest)
			return
		}

		markets, err := db.GetMarketsForGame(r.Context(), gameId)
		if err != nil {
			http.Error(w, `{"error":"failed to load markets"}`, http.StatusInternalServerError)
			return
		}

		if markets == nil {
			markets = []store.Market{}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(marketsResponse{Markets: markets})
	}
}
