package persister

import (
	"context"
	"fmt"

	"github.com/openbook/population-scripts/reader"
	"github.com/openbook/population-scripts/store"
	"github.com/openbook/shared/models"
	"github.com/openbook/shared/models/gen"
)

// PersistOrderOutcomes determines the outcome for each order and inserts it into the database.
// For each order, it examines the lineup's legs against the market outcomes map:
//   - If any market_id in the order's slate is missing from the map, returns an error.
//   - If any market outcome is void, the order outcome is void.
//   - If any market outcome is nil (unresolved), skip (not enough data yet — the leg may be voided).
//   - If any non-void market outcome doesn't match the leg's side, the order outcome is loss.
//   - If all outcomes are non-nil and all match, the order outcome is win.
//
// Returns the number of order outcomes inserted.
func PersistOrderOutcomes(
	ctx context.Context,
	dbStore *store.Store,
	orders []*models.Order,
	marketOutcomes reader.MarketOutcomeMap,
) (int, error) {
	insertedCount := 0

	for _, order := range orders {
		outcome, ok, err := resolveOrderOutcome(order, marketOutcomes)
		if err != nil {
			return insertedCount, fmt.Errorf("order_id %s: %w", order.ID, err)
		}
		if !ok {
			continue
		}

		err = dbStore.InsertOrderOutcome(ctx, order.ID, outcome)
		if err != nil {
			return insertedCount, fmt.Errorf("order_id %s: %w", order.ID, err)
		}

		insertedCount++
	}

	return insertedCount, nil
}

// resolveOrderOutcome determines the outcome for a single order based on its lineup legs
// and the market outcomes map. Returns:
//   - (outcome, true, nil) if the outcome can be determined
//   - ("", false, nil) if not enough data yet (some market outcomes are nil, which may later be voided)
//   - ("", false, error) if a market_id is missing from the map
func resolveOrderOutcome(
	order *models.Order,
	marketOutcomes reader.MarketOutcomeMap,
) (gen.OrderOutcome, bool, error) {
	hasVoid := false
	hasMismatch := false
	hasNil := false

	for _, leg := range order.Lineup.Legs {
		outcome, exists := marketOutcomes[leg.MarketID]
		if !exists {
			return "", false, fmt.Errorf(
				"market_id %s in lineup %s not found in market outcomes map",
				leg.MarketID, order.Lineup.ID,
			)
		}

		if outcome == nil {
			hasNil = true
			continue
		}

		if *outcome == gen.MarketOutcomeVoid {
			hasVoid = true
			continue
		}

		if !legMatchesOutcome(leg.Side, *outcome) {
			hasMismatch = true
		}
	}

	if hasVoid {
		return gen.OrderOutcomeVoid, true, nil
	}

	if hasNil {
		return "", false, nil
	}

	if hasMismatch {
		return gen.OrderOutcomeLoss, true, nil
	}

	return gen.OrderOutcomeWin, true, nil
}

// legMatchesOutcome returns true if the leg's side matches the market outcome.
func legMatchesOutcome(side gen.MarketSide, outcome gen.MarketOutcome) bool {
	switch side {
	case gen.MarketSideOver:
		return outcome == gen.MarketOutcomeOver
	case gen.MarketSideUnder:
		return outcome == gen.MarketOutcomeUnder
	default:
		return false
	}
}
