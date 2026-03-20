package ws

import (
	"strings"

	"github.com/openbook/shared/utils"
)

// Channel identifies a WebSocket pub/sub channel.
type Channel string

// Action identifies a client-initiated WebSocket action.
type Action string

// MessageType identifies the event type within a ServerMessage.
type MessageType string

// Message type constants.
const (
	// System channel types.
	MessageTypeSubscribed   MessageType = "subscribed"
	MessageTypeUnsubscribed MessageType = "unsubscribed"
	MessageTypeError        MessageType = "error"

	// request_for_quote channel types.
	MessageTypeRequestForQuote MessageType = "request_for_quote"

	// order_updates channel types.
	MessageTypeNewOrderAcknowledgement    MessageType = "new_order_acknowledgement"
	MessageTypeNewOrderRejection          MessageType = "new_order_rejection"
	MessageTypeCancelOrderAcknowledgement MessageType = "cancel_order_acknowledgement"
	MessageTypeCancelOrderRejection       MessageType = "cancel_order_rejection"
	MessageTypeFill                       MessageType = "fill"
	MessageTypeElimination                MessageType = "elimination"

	// order_pool_snapshot channel types.
	MessageTypeOrderPoolSnapshot MessageType = "order_pool_snapshot"
)

// Channel name constants.
const (
	ChannelOrderUpdates             Channel = "order_updates"
	ChannelRequestForQuote          Channel = "request_for_quote"
	ChannelSystem                   Channel = "system"
	ChannelOrderPoolSnapshotPrefix  Channel = "order_pool_snapshot:slate-"
)

// Action constants.
const (
	ActionSubscribe   Action = "subscribe"
	ActionUnsubscribe Action = "unsubscribe"
)

// ClientMessage is the envelope for all client→server WebSocket messages.
type ClientMessage struct {
	Action  Action  `json:"action" validate:"required"`   // "subscribe" | "unsubscribe"
	Channel Channel `json:"channel" validate:"required"`  // "order_updates" | "request_for_quote"
}

// ServerMessage is the envelope for all server→client WebSocket messages.
type ServerMessage struct {
	Channel Channel     `json:"channel"` // "order_updates" | "request_for_quote" | "system"
	Type    MessageType `json:"type"`    // event type within the channel
	Data    any         `json:"data"`
}

// SubscriptionData is sent on the "system" channel to confirm a subscription change.
type SubscriptionData struct {
	Channel Channel `json:"channel"`
}

// ErrorData is sent on the "system" channel when a client request is invalid.
type ErrorData struct {
	ErrorDescription string `json:"error_description"`
}

// RFQLineupLeg represents a single leg in a request-for-quote.
type RFQLineupLeg struct {
	MarketID utils.UUID `json:"market_id"`
	IsOver   bool       `json:"is_over"`
}

// RFQData is the payload for request_for_quote channel messages.
type RFQData struct {
	LineupLegs []RFQLineupLeg `json:"lineup_legs"`
}

func isValidClientChannel(ch Channel) bool {
	switch ch {
	case ChannelOrderUpdates, ChannelRequestForQuote:
		return true
	}
	return isOrderPoolSnapshotChannel(ch)
}

func isOrderPoolSnapshotChannel(ch Channel) bool {
	suffix, ok := strings.CutPrefix(string(ch), string(ChannelOrderPoolSnapshotPrefix))
	if !ok {
		return false
	}
	_, err := utils.ParseUUID(suffix)
	return err == nil
}

// ---------------------------------------------------------------------------
// order_updates data payloads
// ---------------------------------------------------------------------------

// NewOrderAcknowledgementData is sent when a new order is accepted.
type NewOrderAcknowledgementData struct {
	ClientOrderID uint64     `json:"client_order_id"`
	OrderID       utils.UUID `json:"order_id"`
}

// NewOrderRejectionData is sent when a new order is rejected.
type NewOrderRejectionData struct {
	ClientOrderID    uint64     `json:"client_order_id"`
	OrderID          utils.UUID `json:"order_id"`
	ErrorDescription string     `json:"error_description"`
}

// CancelOrderAcknowledgementData is sent when a cancel request succeeds.
type CancelOrderAcknowledgementData struct {
	OrderID utils.UUID `json:"order_id"`
}

// CancelOrderRejectionData is sent when a cancel request fails.
type CancelOrderRejectionData struct {
	OrderID          utils.UUID `json:"order_id"`
	ErrorDescription string     `json:"error_description"`
}

// EliminationData is sent when an order is eliminated from the book.
type EliminationData struct {
	OrderID utils.UUID `json:"order_id"`
}

// FillData is sent when an order is matched (one per fill event).
type FillData struct {
	FillEventID     utils.UUID `json:"fill_event_id"`
	OrderID         utils.UUID `json:"order_id"`
	IsAggressor     bool       `json:"is_aggressor"`
	MatchedQuantity uint64     `json:"matched_quantity"`
	MatchedPortion  uint64     `json:"matched_portion"`
	IsComplete      bool       `json:"is_complete"`
}

// ---------------------------------------------------------------------------
// order_pool_snapshot data payloads
// ---------------------------------------------------------------------------

// OrderPoolSnapshotOrder represents a single order at a price level in a WS message.
// Intentionally omits order_id and user_id — those are internal fields not exposed to clients.
type OrderPoolSnapshotOrder struct {
	QuantityRemaining uint64 `json:"quantity_remaining"`
	ClientOrderID     uint64 `json:"client_order_id"`
}

// OrderPoolSnapshotLevel represents a single price level within a lineup book.
type OrderPoolSnapshotLevel struct {
	Portion uint64                   `json:"portion"`
	Orders  []OrderPoolSnapshotOrder `json:"orders"`
}

// OrderPoolSnapshotLineupBook represents the order book for a specific lineup.
type OrderPoolSnapshotLineupBook struct {
	IsOver []bool                   `json:"is_over"`
	Levels []OrderPoolSnapshotLevel `json:"levels"`
}

// OrderPoolSnapshotData is the payload for order_pool_snapshot channel messages.
type OrderPoolSnapshotData struct {
	SlateID        utils.UUID                    `json:"slate_id"`
	LegSecurityIDs []utils.UUID                  `json:"leg_security_ids"`
	LineupBooks    []OrderPoolSnapshotLineupBook `json:"lineup_books"`
	TotalUnits     uint64                        `json:"total_units"`
}
