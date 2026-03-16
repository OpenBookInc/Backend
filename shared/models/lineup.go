package models

import (
	"fmt"

	"github.com/openbook/shared/models/gen"
	"github.com/openbook/shared/utils"
)

// LineupLeg represents a single leg of a lineup (a market + side pair)
type LineupLeg struct {
	MarketID utils.UUID     `json:"market_id"`
	Side     gen.MarketSide `json:"side"`
}

// Lineup represents an exchange lineup (one of 2^N combinations of over/under for a slate)
type Lineup struct {
	ID          utils.UUID `json:"id"`
	SlateID     utils.UUID `json:"slate_id"`
	LineupIndex int        `json:"lineup_index"`
	Legs        []LineupLeg
	Slate       *Slate `json:"-"`
}

// String returns a formatted string representation of the Lineup
func (l *Lineup) String() string {
	return fmt.Sprintf("\nLineup (DB ID: %s)\n  SlateID: %s, Index: %d, Legs: %d\n",
		l.ID.String(), l.SlateID.String(), l.LineupIndex, len(l.Legs))
}
