package store

import (
	"context"
	"fmt"

	"github.com/openbook/shared/models/gen"
	"github.com/openbook/shared/utils"
)

// UngradedMarket represents a market (NBA or NFL) that does not yet have an entry in market_outcomes.
type UngradedMarket struct {
	MarketID   utils.UUID
	MarketType gen.MarketEntity
}

// GetUngradedMarkets returns all markets from nba_markets and nfl_markets that do not yet
// have an entry in market_outcomes.
func (s *Store) GetUngradedMarkets(ctx context.Context) ([]UngradedMarket, error) {
	query := `
		SELECT m.id, $1::market_entity_type AS market_type
		FROM nba_markets m
		WHERE NOT EXISTS (
			SELECT 1 FROM market_outcomes mo WHERE mo.market_id = m.id
		)
		UNION ALL
		SELECT m.id, $2::market_entity_type AS market_type
		FROM nfl_markets m
		WHERE NOT EXISTS (
			SELECT 1 FROM market_outcomes mo WHERE mo.market_id = m.id
		)
	`

	rows, err := s.pool.Query(ctx, query, string(gen.MarketEntityNbaMarket), string(gen.MarketEntityNflMarket))
	if err != nil {
		return nil, fmt.Errorf("failed to query ungraded markets: %w", err)
	}
	defer rows.Close()

	var markets []UngradedMarket
	for rows.Next() {
		var m UngradedMarket
		if err := rows.Scan(&m.MarketID, &m.MarketType); err != nil {
			return nil, fmt.Errorf("failed to scan ungraded market: %w", err)
		}
		markets = append(markets, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating ungraded markets: %w", err)
	}

	return markets, nil
}
