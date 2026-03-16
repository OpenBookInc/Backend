package store

import (
	"context"
	"fmt"

	"github.com/openbook/shared/models"
)

// GetCompletedUngradedOrders returns all orders that are complete (per is_exchange_order_complete)
// and do not yet have an entry in order_outcomes.
// Each returned Order has its Lineup (and Lineup.Slate) pointer resolved.
func (s *Store) GetCompletedUngradedOrders(ctx context.Context) ([]*models.Order, error) {
	query := `
		SELECT o.id, o.lineup_id, o.user_id, o.order_type, o.portion, o.quantity, o.client_order_id
		FROM exchange_orders o
		JOIN exchange_order_states os ON os.order_id = o.id
		WHERE is_exchange_order_complete(os.status)
		  AND NOT EXISTS (
			SELECT 1 FROM order_outcomes oo WHERE oo.order_id = o.id
		  )
	`

	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query completed ungraded orders: %w", err)
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.LineupID, &o.UserID, &o.OrderType, &o.Portion, &o.Quantity, &o.ClientOrderID); err != nil {
			return nil, fmt.Errorf("failed to scan order row: %w", err)
		}
		orders = append(orders, &o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating order rows: %w", err)
	}

	// Resolve Lineup (and Slate) pointers for each order
	for _, o := range orders {
		lineup, err := s.GetLineupByID(ctx, o.LineupID)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve lineup for order %s: %w", o.ID, err)
		}
		o.Lineup = lineup

		models.Registry.RegisterOrder(o)
	}

	return orders, nil
}
