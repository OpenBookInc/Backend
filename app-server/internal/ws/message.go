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

	// request_for_quote channel types.
	MessageTypeRequestForQuote MessageType = "request_for_quote"

	// order_updates channel types (mirror gateway.OrderEventType values).
	MessageTypeNewOrderAck    MessageType = "new_order_ack"
	MessageTypeCancelOrderAck MessageType = "cancel_order_ack"
	MessageTypeFill           MessageType = "fill"
	MessageTypeElimination    MessageType = "elimination"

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
