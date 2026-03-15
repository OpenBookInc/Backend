package reader

import (
	"context"
	"fmt"

	"github.com/openbook/population-scripts/store"
)

// ReadUngradedMarkets returns all markets across all leagues that do not yet have
// an entry in market_outcomes.
func ReadUngradedMarkets(ctx context.Context, dbStore *store.Store) ([]store.UngradedMarket, error) {
	markets, err := dbStore.GetUngradedMarkets(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read ungraded markets: %w", err)
	}

	return markets, nil
}
