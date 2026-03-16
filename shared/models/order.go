package models

import (
	"fmt"

	"github.com/openbook/shared/models/gen"
	"github.com/openbook/shared/utils"
)

// Order represents an exchange order
type Order struct {
	ID            utils.UUID         `json:"id"`
	LineupID      utils.UUID         `json:"lineup_id"`
	UserID        utils.UUID         `json:"user_id"`
	OrderType     gen.ExchangeOrder  `json:"order_type"`
	Portion       int64              `json:"portion"`
	Quantity      int64              `json:"quantity"`
	ClientOrderID int64              `json:"client_order_id"`
	Lineup        *Lineup            `json:"-"`
}

// String returns a formatted string representation of the Order
func (o *Order) String() string {
	return fmt.Sprintf("\nOrder (DB ID: %s)\n  UserID: %s, LineupID: %s, Type: %s, Portion: %d, Quantity: %d\n",
		o.ID.String(), o.UserID.String(), o.LineupID.String(), o.OrderType, o.Portion, o.Quantity)
}
