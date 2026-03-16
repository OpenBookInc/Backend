package store

import (
	"context"
	"fmt"

	"github.com/openbook/shared/models"
	"github.com/openbook/shared/utils"
)

// GetSlateByID returns a Slate by its database UUID.
// Always queries the database and updates the registry.
func (s *Store) GetSlateByID(ctx context.Context, id utils.UUID) (*models.Slate, error) {
	query := `
		SELECT id, market_ids, total_units
		FROM exchange_slates
		WHERE id = $1
	`

	var slate models.Slate
	var marketIDs []utils.UUID
	if err := s.pool.QueryRow(ctx, query, id).Scan(&slate.ID, &marketIDs, &slate.TotalUnits); err != nil {
		return nil, fmt.Errorf("failed to get slate %s: %w", id, err)
	}
	slate.MarketIDs = marketIDs

	return models.Registry.RegisterSlate(&slate), nil
}
