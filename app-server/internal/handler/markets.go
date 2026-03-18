package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/openbook/app-server/internal/respond"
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
			respond.Error(w, http.StatusBadRequest, "invalid gameId")
			return
		}

		markets, err := db.GetMarketsForGame(r.Context(), gameId)
		if err != nil {
			respond.Error(w, http.StatusInternalServerError, "failed to load markets")
			return
		}

		if markets == nil {
			markets = []store.Market{}
		}

		respond.JSON(w, marketsResponse{Markets: markets})
	}
}
