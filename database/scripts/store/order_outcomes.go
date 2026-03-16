package store

import (
	"context"
	"fmt"

	"github.com/openbook/shared/models/gen"
	"github.com/openbook/shared/utils"
)

// InsertOrderOutcome inserts an order outcome by calling the insert_order_outcome SQL function.
// The SQL function verifies that the order is complete and handles payouts.
func (s *Store) InsertOrderOutcome(ctx context.Context, orderID utils.UUID, outcome gen.OrderOutcome) error {
	query := `SELECT insert_order_outcome($1, $2::order_outcome_type)`

	_, err := s.pool.Exec(ctx, query, orderID, string(outcome))
	if err != nil {
		return fmt.Errorf("failed to insert order outcome (order_id=%s, outcome=%s): %w",
			orderID, outcome, err)
	}

	return nil
}

// GetMarketOutcomesForMarkets returns the market outcome for each of the given market IDs.
// Returns a map where every requested market_id is a key. The value is nil if no
// market_outcome entry exists yet, or a pointer to the outcome if it does.
func (s *Store) GetMarketOutcomesForMarkets(ctx context.Context, marketIDs []utils.UUID) (map[utils.UUID]*gen.MarketOutcome, error) {
	if len(marketIDs) == 0 {
		return make(map[utils.UUID]*gen.MarketOutcome), nil
	}

	// Initialize all keys as nil (no outcome)
	result := make(map[utils.UUID]*gen.MarketOutcome, len(marketIDs))
	for _, id := range marketIDs {
		result[id] = nil
	}

	query := `
		SELECT market_id, outcome
		FROM market_outcomes
		WHERE market_id = ANY($1)
	`

	rows, err := s.pool.Query(ctx, query, marketIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to query market outcomes: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var marketID utils.UUID
		var outcome gen.MarketOutcome
		if err := rows.Scan(&marketID, &outcome); err != nil {
			return nil, fmt.Errorf("failed to scan market outcome row: %w", err)
		}
		result[marketID] = &outcome
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating market outcome rows: %w", err)
	}

	return result, nil
}
