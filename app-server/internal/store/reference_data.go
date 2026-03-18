package store

import (
	"context"

	"github.com/openbook/shared/models"
)

type GameWithStatus struct {
	models.Game
	Status string `json:"status"`
}

type ReferenceData struct {
	League      string              `json:"league"`
	Teams       []models.Team       `json:"teams"`
	Games       []GameWithStatus    `json:"games"`
	Individuals []models.Individual `json:"individuals"`
}

func (s *Store) GetReferenceData(ctx context.Context, league string) (*ReferenceData, error) {
	teams, err := s.getTeams(ctx, league)
	if err != nil {
		return nil, err
	}

	games, err := s.getTodaysGames(ctx, league)
	if err != nil {
		return nil, err
	}

	individuals, err := s.getIndividuals(ctx, league)
	if err != nil {
		return nil, err
	}

	return &ReferenceData{
		League:      league,
		Teams:       teams,
		Games:       games,
		Individuals: individuals,
	}, nil
}

func (s *Store) getTeams(ctx context.Context, league string) ([]models.Team, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT t.id, t.name, t.alias, t.market, t.sportradar_id, t.division_id,
		       t.venue_name, t.venue_city, t.venue_state
		FROM teams t
		JOIN divisions d ON t.division_id = d.id
		JOIN conferences c ON d.conference_id = c.id
		JOIN leagues l ON c.league_id = l.id
		WHERE LOWER(l.name) = LOWER($1)
		ORDER BY t.market, t.name
	`, league)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []models.Team
	for rows.Next() {
		var t models.Team
		if err := rows.Scan(&t.ID, &t.Name, &t.Alias, &t.Market, &t.SportradarID,
			&t.DivisionID, &t.VenueName, &t.VenueCity, &t.VenueState); err != nil {
			return nil, err
		}
		teams = append(teams, t)
	}
	return teams, rows.Err()
}

func (s *Store) getTodaysGames(ctx context.Context, league string) ([]GameWithStatus, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT g.id, g.contender_id_a, g.contender_id_b, g.sportradar_id,
		       g.scheduled_start_time, gs.status
		FROM games g
		JOIN game_statuses gs ON gs.game_id = g.id
		JOIN teams t ON g.contender_id_a = t.id
		JOIN divisions d ON t.division_id = d.id
		JOIN conferences c ON d.conference_id = c.id
		JOIN leagues l ON c.league_id = l.id
		WHERE LOWER(l.name) = LOWER($1)
		  AND g.scheduled_start_time::date = CURRENT_DATE
		ORDER BY g.scheduled_start_time
	`, league)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var games []GameWithStatus
	for rows.Next() {
		var g GameWithStatus
		if err := rows.Scan(&g.ID, &g.ContenderIDA, &g.ContenderIDB, &g.SportradarID,
			&g.ScheduledStartTime, &g.Status); err != nil {
			return nil, err
		}
		games = append(games, g)
	}
	return games, rows.Err()
}

func (s *Store) getIndividuals(ctx context.Context, league string) ([]models.Individual, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT i.id, i.display_name, i.abbreviated_name, i.date_of_birth,
		       i.sportradar_id, i.league_id, i.position, i.jersey_number
		FROM individuals i
		JOIN leagues l ON i.league_id = l.id
		WHERE LOWER(l.name) = LOWER($1)
		ORDER BY i.display_name
	`, league)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var individuals []models.Individual
	for rows.Next() {
		var ind models.Individual
		if err := rows.Scan(&ind.ID, &ind.DisplayName, &ind.AbbreviatedName, &ind.DateOfBirth,
			&ind.SportradarID, &ind.LeagueID, &ind.Position, &ind.JerseyNumber); err != nil {
			return nil, err
		}
		individuals = append(individuals, ind)
	}
	return individuals, rows.Err()
}
