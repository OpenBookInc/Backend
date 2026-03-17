package handler

import (
	"encoding/json"
	"net/http"

	"github.com/openbook/app-server/internal/auth"
	"github.com/openbook/app-server/internal/store"
)

type orderHistoryResponse struct {
	Orders []store.OrderHistoryEntry `json:"orders"`
}

func OrderHistory(db *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := auth.UserIDFromContext(r.Context())

		orders, err := db.GetOrderHistory(r.Context(), userID)
		if err != nil {
			http.Error(w, `{"error":"failed to load order history"}`, http.StatusInternalServerError)
			return
		}

		if orders == nil {
			orders = []store.OrderHistoryEntry{}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(orderHistoryResponse{Orders: orders})
	}
}
