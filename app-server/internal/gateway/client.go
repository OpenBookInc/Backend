package gateway

import (
	"context"

	"github.com/openbook/shared/utils"
)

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
}
