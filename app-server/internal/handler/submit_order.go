package handler

import (
	"log"
	"net/http"

	"github.com/openbook/app-server/internal/auth"
	"github.com/openbook/app-server/internal/gateway"
	"github.com/openbook/app-server/internal/respond"
	"github.com/openbook/app-server/internal/validate"
	"github.com/openbook/shared/models/gen"
	"github.com/openbook/shared/utils"
)

type submitOrderLeg struct {
	MarketID utils.UUID `json:"market_id" validate:"required,uuid"`
	IsOver   bool       `json:"is_over"`
}

type submitOrderRequest struct {
	Quantity      uint64           `json:"quantity" validate:"required"`
	Portion       uint64           `json:"portion" validate:"required"`
	OrderType     gen.ExchangeOrder `json:"order_type" validate:"required,oneof=limit market"`
	ClientOrderID uint64           `json:"client_order_id"` // not "required" because 0 is a valid client order ID and "required" for uint64 only checks for non-0
	LineupLegs    []submitOrderLeg `json:"lineup_legs" validate:"required,min=1,dive"`
}

func SubmitOrder(gw gateway.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := auth.UserIDFromContext(r.Context())

		var req submitOrderRequest
		if err := validate.DecodeAndValidate(r, &req); err != nil {
			respond.Error(w, http.StatusBadRequest, err.Error())
			return
		}

		log.Printf("[submit-order] user=%s quantity=%d portion=%d order_type=%s client_order_id=%d legs=%d",
			userID, req.Quantity, req.Portion, req.OrderType, req.ClientOrderID, len(req.LineupLegs))
		for i, leg := range req.LineupLegs {
			log.Printf("[submit-order]   leg[%d] market_id=%s is_over=%t", i, leg.MarketID, leg.IsOver)
		}

		legs := make([]gateway.Leg, len(req.LineupLegs))
		for i, leg := range req.LineupLegs {
			legs[i] = gateway.Leg{
				LegSecurityID: leg.MarketID,
				IsOver:        leg.IsOver,
			}
		}

		orderType := gateway.OrderTypeLimit
		if req.OrderType == gen.ExchangeOrderMarket {
			orderType = gateway.OrderTypeMarket
		}

		gw.SubmitOrder(gateway.NewOrderRequest{
			UserID:        userID,
			ClientOrderID: req.ClientOrderID,
			Legs:          legs,
			OrderType:     orderType,
			Portion:       req.Portion,
			Quantity:      req.Quantity,
		})

		respond.JSON(w, map[string]string{"status": "received"})
	}
}
