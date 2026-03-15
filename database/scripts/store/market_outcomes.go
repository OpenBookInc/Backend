package store

import (
	"context"
	"fmt"

	"github.com/openbook/shared/models/gen"
	"github.com/openbook/shared/utils"
)

// MarketOutcomeForInsert contains the data needed to insert a market outcome
type MarketOutcomeForInsert struct {
	MarketID   utils.UUID
	MarketType gen.MarketEntity
	Outcome    gen.MarketOutcome
}

// InsertMarketOutcome inserts a market outcome into the database.
// Uses INSERT only (no ON CONFLICT) — a duplicate insert will fail.
func (s *Store) InsertMarketOutcome(ctx context.Context, o *MarketOutcomeForInsert) error {
	query := `
		INSERT INTO market_outcomes (market_id, market_type, outcome)
		VALUES ($1, $2::market_entity_type, $3::market_outcome_type)
	`

	_, err := s.pool.Exec(ctx, query, o.MarketID, o.MarketType, o.Outcome)
	if err != nil {
		return fmt.Errorf("failed to insert market outcome (market_id=%s, market_type=%s, outcome=%s): %w",
			o.MarketID, o.MarketType, o.Outcome, err)
	}

	return nil
}
