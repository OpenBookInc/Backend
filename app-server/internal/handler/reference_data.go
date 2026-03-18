package handler

import (
	"net/http"
	"strings"

	"github.com/openbook/app-server/internal/respond"
	"github.com/openbook/app-server/internal/store"
)

func ReferenceData(db *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		league := strings.ToLower(r.URL.Query().Get("league"))
		if league == "" {
			respond.Error(w, http.StatusBadRequest, "league query parameter is required (nba or nfl)")
			return
		}
		if league != "nba" && league != "nfl" {
			respond.Error(w, http.StatusBadRequest, "league must be nba or nfl")
			return
		}

		data, err := db.GetReferenceData(r.Context(), league)
		if err != nil {
			respond.Error(w, http.StatusInternalServerError, "failed to load reference data")
			return
		}

		respond.JSON(w, data)
	}
}
