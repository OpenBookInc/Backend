package handler

import (
	"log"
	"net/http"

	"github.com/openbook/app-server/internal/auth"
	"github.com/openbook/app-server/internal/gateway"
	"github.com/openbook/app-server/internal/respond"
	"github.com/openbook/app-server/internal/validate"
	"github.com/openbook/shared/utils"
)

type cancelOrderRequest struct {
	OrderID utils.UUID `json:"order_id" validate:"required,uuid"`
}

func CancelOrder(gw gateway.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := auth.UserIDFromContext(r.Context())

		var req cancelOrderRequest
		if err := validate.DecodeAndValidate(r, &req); err != nil {
			respond.Error(w, http.StatusBadRequest, err.Error())
			return
		}

		log.Printf("[cancel-order] user=%s order_id=%s", userID, req.OrderID)

		gw.CancelOrder(gateway.CancelOrderRequest{OrderID: req.OrderID})

		respond.JSON(w, map[string]string{"status": "received"})
	}
}
