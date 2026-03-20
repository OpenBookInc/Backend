package store

import (
	"context"

	"github.com/openbook/shared/utils"
)

type OrderHistoryEntry struct {
	OrderID    utils.UUID `json:"orderId"`
	Status     string     `json:"status"`
	OrderUnits int64      `json:"orderUnits"`
	MatchedUnits int64    `json:"matchedUnits"`
	Outcome    string     `json:"outcome"`
}

func (s *Store) GetOrderHistory(ctx context.Context, userID utils.UUID) ([]OrderHistoryEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			o.id,
			os.status,
			o.quantity * o.portion AS order_units,
			calculate_total_matched_units(o.id) AS matched_units,
			COALESCE(
				(
					SELECT mo.outcome::text
					FROM exchange_lineups l
					JOIN exchange_slates sl ON sl.id = l.slate_id
					CROSS JOIN LATERAL unnest(sl.market_ids) AS mid
					JOIN market_outcomes mo ON mo.market_id = mid
					WHERE l.id = o.lineup_id
					LIMIT 1
				),
				'pending'
			) AS outcome
		FROM exchange_orders o
		JOIN exchange_order_states os ON os.order_id = o.id
		WHERE o.user_id = $1
		ORDER BY o.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []OrderHistoryEntry
	for rows.Next() {
		var e OrderHistoryEntry
		if err := rows.Scan(&e.OrderID, &e.Status, &e.OrderUnits, &e.MatchedUnits, &e.Outcome); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
