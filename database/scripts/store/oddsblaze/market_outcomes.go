package oddsblaze

import (
	"context"
	"fmt"

	"github.com/openbook/population-scripts/store"
	"github.com/openbook/shared/models/gen"
	"github.com/openbook/shared/utils"
)

// OddsBlazeMarketOutcomeRow represents a single odds_blaze market entry and its optional outcome.
type OddsBlazeMarketOutcomeRow struct {
	MarketID    utils.UUID
	OddsBlazeID string
	Side        gen.MarketSide
	Outcome     *gen.OddsBlazeMarketOutcome // nil if no outcome exists yet
}

// GetOddsBlazeOutcomesForMarkets returns all odds_blaze_market_ids entries and their optional
// outcomes for the given market IDs. Results are grouped by market_id in the returned slice.
// Markets with zero odds_blaze entries will have no rows in the result.
func GetOddsBlazeOutcomesForMarkets(s *store.Store, ctx context.Context, marketIDs []utils.UUID) ([]OddsBlazeMarketOutcomeRow, error) {
	if len(marketIDs) == 0 {
		return nil, nil
	}

	query := `
		SELECT
			obmi.entity_id,
			obmi.odds_blaze_id,
			obmi.side,
			obmo.outcome
		FROM odds_blaze_market_ids obmi
		LEFT JOIN odds_blaze_market_outcomes obmo ON obmi.odds_blaze_id = obmo.odds_blaze_id
		WHERE obmi.entity_id = ANY($1)
	`

	rows, err := s.Pool().Query(ctx, query, marketIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to query OddsBlaze outcomes for markets: %w", err)
	}
	defer rows.Close()

	var results []OddsBlazeMarketOutcomeRow
	for rows.Next() {
		var r OddsBlazeMarketOutcomeRow
		var outcome *string
		if err := rows.Scan(&r.MarketID, &r.OddsBlazeID, &r.Side, &outcome); err != nil {
			return nil, fmt.Errorf("failed to scan OddsBlaze outcome row: %w", err)
		}
		if outcome != nil {
			o := gen.OddsBlazeMarketOutcome(*outcome)
			r.Outcome = &o
		}
		results = append(results, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating OddsBlaze outcome rows: %w", err)
	}

	return results, nil
}
