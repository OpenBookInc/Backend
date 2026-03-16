package reader

import (
	"context"
	"fmt"

	"github.com/openbook/population-scripts/store"
	"github.com/openbook/shared/models/gen"
	"github.com/openbook/shared/utils"
)

// MarketOutcomeMap maps a market ID to its optional outcome.
// Every requested market_id will be a key. The value is nil if no outcome exists yet.
type MarketOutcomeMap map[utils.UUID]*gen.MarketOutcome

// ReadMarketOutcomesForMarkets returns the market outcome for each of the given market IDs.
func ReadMarketOutcomesForMarkets(ctx context.Context, dbStore *store.Store, marketIDs []utils.UUID) (MarketOutcomeMap, error) {
	outcomes, err := dbStore.GetMarketOutcomesForMarkets(ctx, marketIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to read market outcomes: %w", err)
	}

	return MarketOutcomeMap(outcomes), nil
}
