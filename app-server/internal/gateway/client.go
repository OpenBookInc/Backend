package gateway

import (
	"context"

	"github.com/openbook/shared/utils"
)

// OrderType mirrors the proto enum.
type OrderType int

const (
	OrderTypeLimit  OrderType = 0
	OrderTypeMarket OrderType = 1
)

// Leg represents a single leg of an order.
type Leg struct {
	LegSecurityID utils.UUID
	IsOver        bool
}

// NewOrderRequest is sent by the app-server to submit an order.
type NewOrderRequest struct {
	UserID        utils.UUID
	ClientOrderID uint64
	Legs          []Leg
	OrderType     OrderType
	Portion       uint64
	Quantity      uint64
}

// CancelOrderRequest is sent by the app-server to cancel a resting order.
type CancelOrderRequest struct {
	OrderID utils.UUID
}

// SlateLineup is a single lineup within a slate.
type SlateLineup struct {
	LineupID utils.UUID
	IsOver   []bool
}

// SlateDefinition is the app-server's view of a slate.
type SlateDefinition struct {
	SlateID        utils.UUID
	LegSecurityIDs []utils.UUID
	TotalUnits     uint64
	Lineups        []SlateLineup
}

// Client is the interface the app-server uses to communicate with the gateway.
type Client interface {
	SubmitOrder(req NewOrderRequest)
	CancelOrder(req CancelOrderRequest)
	EnsureSlate(ctx context.Context, marketIDs []utils.UUID) (SlateDefinition, error)
	SyncActiveOrders(ctx context.Context) error
}
