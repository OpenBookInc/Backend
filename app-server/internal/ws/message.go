package ws

import "github.com/openbook/shared/utils"

// Channel name constants.
const (
	ChannelOrderUpdates    = "order_updates"
	ChannelRequestForQuote = "request_for_quote"
	ChannelSystem          = "system"
)

// ClientMessage is the envelope for all client→server WebSocket messages.
type ClientMessage struct {
	Action  string `json:"action"`  // "subscribe" | "unsubscribe"
	Channel string `json:"channel"` // "order_updates" | "request_for_quote"
}

// ServerMessage is the envelope for all server→client WebSocket messages.
type ServerMessage struct {
	Channel string      `json:"channel"` // "order_updates" | "request_for_quote" | "system"
	Type    string      `json:"type"`    // event type within the channel
	Data    interface{} `json:"data"`
}

// SubscriptionData is sent on the "system" channel to confirm a subscription change.
type SubscriptionData struct {
	Channel string `json:"channel"`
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

func isValidChannel(ch string) bool {
	return ch == ChannelOrderUpdates || ch == ChannelRequestForQuote
}
