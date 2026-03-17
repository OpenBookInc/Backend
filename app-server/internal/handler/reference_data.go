package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/openbook/app-server/internal/store"
)

func ReferenceData(db *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		league := strings.ToLower(r.URL.Query().Get("league"))
		if league == "" {
			http.Error(w, `{"error":"league query parameter is required (nba or nfl)"}`, http.StatusBadRequest)
			return
		}
		if league != "nba" && league != "nfl" {
			http.Error(w, `{"error":"league must be nba or nfl"}`, http.StatusBadRequest)
			return
		}

		data, err := db.GetReferenceData(r.Context(), league)
		if err != nil {
			http.Error(w, `{"error":"failed to load reference data"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(data)
	}
}
