package store

import (
	"context"
	"fmt"

	"github.com/openbook/shared/utils"
	"github.com/shopspring/decimal"
)

type Market struct {
	ID           utils.UUID      `json:"id"`
	Sport        string          `json:"sport"`
	MarketType   string          `json:"marketType"`
	MarketLine   decimal.Decimal `json:"marketLine"`
	IndividualId utils.UUID      `json:"individualId"`
	GameId       utils.UUID      `json:"gameId"`
}

func (s *Store) GetMarketsForGame(ctx context.Context, gameId utils.UUID) ([]Market, error) {
	league, err := s.getGameLeague(ctx, gameId)
	if err != nil {
		return nil, err
	}

	var query string
	switch league {
	case "nba":
		query = `
			SELECT m.id, m.market_type, m.market_line, m.individual_id, m.game_id
			FROM nba_markets m
			WHERE m.game_id = $1
		`
	case "nfl":
		query = `
			SELECT m.id, m.market_type, m.market_line, m.individual_id, m.game_id
			FROM nfl_markets m
			WHERE m.game_id = $1
		`
	default:
		return nil, fmt.Errorf("unsupported league: %s", league)
	}

	rows, err := s.pool.Query(ctx, query, gameId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var markets []Market
	for rows.Next() {
		var m Market
		if err := rows.Scan(&m.ID, &m.MarketType, &m.MarketLine, &m.IndividualId, &m.GameId); err != nil {
			return nil, err
		}
		m.Sport = league
		markets = append(markets, m)
	}
	return markets, rows.Err()
}

func (s *Store) getGameLeague(ctx context.Context, gameId utils.UUID) (string, error) {
	var league string
	err := s.pool.QueryRow(ctx, `
		SELECT LOWER(l.name)
		FROM games g
		JOIN teams t ON g.contender_id_a = t.id
		JOIN divisions d ON t.division_id = d.id
		JOIN conferences c ON d.conference_id = c.id
		JOIN leagues l ON c.league_id = l.id
		WHERE g.id = $1
	`, gameId).Scan(&league)
	if err != nil {
		return "", fmt.Errorf("failed to determine league for game %s: %w", gameId, err)
	}
	return league, nil
}
