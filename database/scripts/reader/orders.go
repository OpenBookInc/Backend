package reader

import (
	"context"
	"fmt"

	"github.com/openbook/population-scripts/store"
	"github.com/openbook/shared/models"
)

// ReadCompletedUngradedOrders returns all orders that are complete and do not yet
// have an entry in order_outcomes. Each returned Order has its Lineup and Slate resolved.
func ReadCompletedUngradedOrders(ctx context.Context, dbStore *store.Store) ([]*models.Order, error) {
	orders, err := dbStore.GetCompletedUngradedOrders(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read completed ungraded orders: %w", err)
	}

	return orders, nil
}
