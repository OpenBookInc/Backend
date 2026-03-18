package handler

import (
	"net/http"

	"github.com/openbook/app-server/internal/gateway"
	"github.com/openbook/app-server/internal/respond"
	"github.com/openbook/app-server/internal/validate"
	"github.com/openbook/shared/utils"
)

type ensureSlateRequest struct {
	MarketIDs []utils.UUID `json:"market_ids" validate:"required,min=1,dive"`
}

type slateLineupResponse struct {
	LineupID utils.UUID `json:"lineup_id"`
	IsOver   []bool     `json:"is_over"`
}

type ensureSlateResponse struct {
	SlateID    utils.UUID            `json:"slate_id"`
	TotalUnits uint64                `json:"total_units"`
	Lineups    []slateLineupResponse `json:"lineups"`
}

func EnsureSlate(gw gateway.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req ensureSlateRequest
		if err := validate.DecodeAndValidate(r, &req); err != nil {
			respond.Error(w, http.StatusBadRequest, err.Error())
			return
		}

		def, err := gw.EnsureSlate(r.Context(), req.MarketIDs)
		if err != nil {
			respond.Error(w, http.StatusBadGateway, "gateway error: "+err.Error())
			return
		}

		lineups := make([]slateLineupResponse, len(def.Lineups))
		for i, lu := range def.Lineups {
			lineups[i] = slateLineupResponse{
				LineupID: lu.LineupID,
				IsOver:   lu.IsOver,
			}
		}

		respond.JSON(w, ensureSlateResponse{
			SlateID:    def.SlateID,
			TotalUnits: def.TotalUnits,
			Lineups:    lineups,
		})
	}
}
