package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/openbook/shared/models"
	"github.com/openbook/shared/models/gen"
	"github.com/openbook/shared/utils"
)

// lineupLegJSON is the JSON representation of a lineup leg stored in the database.
type lineupLegJSON struct {
	MarketID string `json:"market_id"`
	Side     string `json:"side"`
}

// GetLineupByID returns a Lineup by its database UUID.
// Resolves the Slate pointer. Always queries the database and updates the registry.
func (s *Store) GetLineupByID(ctx context.Context, id utils.UUID) (*models.Lineup, error) {
	query := `
		SELECT id, slate_id, lineup_index, legs
		FROM exchange_lineups
		WHERE id = $1
	`

	var lineup models.Lineup
	var legsJSON []byte
	if err := s.pool.QueryRow(ctx, query, id).Scan(&lineup.ID, &lineup.SlateID, &lineup.LineupIndex, &legsJSON); err != nil {
		return nil, fmt.Errorf("failed to get lineup %s: %w", id, err)
	}

	legs, err := parseLegsJSON(legsJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to parse legs for lineup %s: %w", id, err)
	}
	lineup.Legs = legs

	slate, err := s.GetSlateByID(ctx, lineup.SlateID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve slate for lineup %s: %w", id, err)
	}
	lineup.Slate = slate

	return models.Registry.RegisterLineup(&lineup), nil
}

// parseLegsJSON parses the JSONB legs column into a slice of LineupLeg.
func parseLegsJSON(data []byte) ([]models.LineupLeg, error) {
	var raw []lineupLegJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to unmarshal legs JSON: %w", err)
	}

	legs := make([]models.LineupLeg, len(raw))
	for i, r := range raw {
		marketID, err := utils.ParseUUID(r.MarketID)
		if err != nil {
			return nil, fmt.Errorf("invalid market_id in leg %d: %w", i, err)
		}
		legs[i] = models.LineupLeg{
			MarketID: marketID,
			Side:     gen.MarketSide(r.Side),
		}
	}

	return legs, nil
}
