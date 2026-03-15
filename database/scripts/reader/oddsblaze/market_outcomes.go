package oddsblaze

import (
	"context"
	"fmt"

	"github.com/openbook/population-scripts/store"
	store_oddsblaze "github.com/openbook/population-scripts/store/oddsblaze"
	"github.com/openbook/shared/models/gen"
	"github.com/openbook/shared/utils"
)

// OddsBlazeMarketEntry represents a single odds_blaze market and its optional outcome for a market.
type OddsBlazeMarketEntry struct {
	OddsBlazeID string
	Side        gen.MarketSide
	Outcome     *gen.OddsBlazeMarketOutcome // nil if no outcome exists yet
}

// MarketOddsBlazeOutcomes maps a market ID to its associated odds_blaze entries and outcomes.
type MarketOddsBlazeOutcomes map[utils.UUID][]OddsBlazeMarketEntry

// ReadOddsBlazeOutcomesForMarkets reads the odds_blaze_market_ids and their optional outcomes
// for all given market IDs. Returns a map of market_id -> list of odds_blaze entries.
// Markets with zero odds_blaze entries will not appear in the map.
func ReadOddsBlazeOutcomesForMarkets(ctx context.Context, dbStore *store.Store, marketIDs []utils.UUID) (MarketOddsBlazeOutcomes, error) {
	rows, err := store_oddsblaze.GetOddsBlazeOutcomesForMarkets(dbStore, ctx, marketIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to read OddsBlaze outcomes for markets: %w", err)
	}

	result := make(MarketOddsBlazeOutcomes)
	for _, r := range rows {
		result[r.MarketID] = append(result[r.MarketID], OddsBlazeMarketEntry{
			OddsBlazeID: r.OddsBlazeID,
			Side:        r.Side,
			Outcome:     r.Outcome,
		})
	}

	return result, nil
}
