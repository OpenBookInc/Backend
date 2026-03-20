package handler

import (
	"net/http"

	"github.com/openbook/app-server/internal/auth"
	"github.com/openbook/app-server/internal/respond"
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
			respond.Error(w, http.StatusInternalServerError, "failed to load order history")
			return
		}

		if orders == nil {
			orders = []store.OrderHistoryEntry{}
		}

		respond.JSON(w, orderHistoryResponse{Orders: orders})
	}
}
