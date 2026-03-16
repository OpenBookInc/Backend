package models

import (
	"fmt"

	"github.com/openbook/shared/utils"
)

// Slate represents an exchange slate (a set of markets that can be traded together)
type Slate struct {
	ID         utils.UUID   `json:"id"`
	MarketIDs  []utils.UUID `json:"market_ids"`
	TotalUnits int64        `json:"total_units"`
}

// String returns a formatted string representation of the Slate
func (s *Slate) String() string {
	return fmt.Sprintf("\nSlate (DB ID: %s)\n  Markets: %d, TotalUnits: %d\n",
		s.ID.String(), len(s.MarketIDs), s.TotalUnits)
}
