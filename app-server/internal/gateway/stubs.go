package gateway

import (
	"log"
	"sync"
	"sync/atomic"

	"github.com/openbook/shared/utils"
)

// OrderEventType identifies the kind of order event.
type OrderEventType string

const (
	OrderEventNewOrderAck    OrderEventType = "new_order_ack"
	OrderEventCancelOrderAck OrderEventType = "cancel_order_ack"
	OrderEventFill           OrderEventType = "fill"
	OrderEventElimination    OrderEventType = "elimination"
)

// OrderType mirrors the proto enum.
type OrderType int

const (
	OrderTypeLimit  OrderType = 0
	OrderTypeMarket OrderType = 1
)

// Leg represents a single leg of an order.
type Leg struct {
	LegSecurityID uint64 `json:"legSecurityId"`
	IsOver        bool   `json:"isOver"`
}

// NewOrderRequest is sent by the app-server to submit an order.
type NewOrderRequest struct {
	UserID        utils.UUID `json:"userId"`
	ClientOrderID uint64     `json:"clientOrderId"`
	Legs          []Leg      `json:"legs"`
	OrderType     OrderType  `json:"orderType"`
	Portion       uint64     `json:"portion"`
	Quantity      uint64     `json:"quantity"`
}

// CancelOrderRequest is sent by the app-server to cancel a resting order.
type CancelOrderRequest struct {
	OrderID uint64 `json:"orderId"`
}

// NewOrderAck is the gateway's response to a new order.
type NewOrderAck struct {
	ClientOrderID uint64 `json:"clientOrderId"`
	OrderID       uint64 `json:"orderId"`
	Success       bool   `json:"success"`
	ErrorDescription string `json:"errorDescription,omitempty"`
}

// CancelOrderAck is the gateway's response to a cancel request.
type CancelOrderAck struct {
	OrderID          uint64 `json:"orderId"`
	Success          bool   `json:"success"`
	ErrorDescription string `json:"errorDescription,omitempty"`
}

// FillEvent represents a single fill when an order is matched.
type FillEvent struct {
	FillEventID    uint64 `json:"fillEventId"`
	OrderID        uint64 `json:"orderId"`
	IsAggressor    bool   `json:"isAggressor"`
	MatchedPortion uint64 `json:"matchedPortion"`
	IsComplete     bool   `json:"isComplete"`
}

// EliminationEvent indicates an order has been eliminated from the book.
type EliminationEvent struct {
	OrderID uint64 `json:"orderId"`
}

// OrderEvent is a typed event from the gateway about a user's order.
type OrderEvent struct {
	Type OrderEventType
	Data interface{} // one of: NewOrderAck, CancelOrderAck, FillEvent, EliminationEvent
}

// EventHandler is called when the gateway sends an event to a specific user.
type EventHandler func(userID utils.UUID, event OrderEvent)

// StubGatewayClient simulates communication with the matching-engine-gateway.
// It accepts orders, immediately acks them, and can simulate fills.
type StubGatewayClient struct {
	mu            sync.Mutex
	nextOrderID   atomic.Uint64
	nextFillID    atomic.Uint64
	onEvent       EventHandler
	restingOrders map[uint64]NewOrderRequest // orderID → request
}

// NewStubGatewayClient creates a stub gateway client.
// The onEvent handler is called (in a goroutine) for each gateway event.
func NewStubGatewayClient(onEvent EventHandler) *StubGatewayClient {
	s := &StubGatewayClient{
		onEvent:       onEvent,
		restingOrders: make(map[uint64]NewOrderRequest),
	}
	s.nextOrderID.Store(1)
	s.nextFillID.Store(1)
	return s
}

// SubmitOrder accepts an order and sends back a NewOrderAck.
func (s *StubGatewayClient) SubmitOrder(req NewOrderRequest) {
	orderID := s.nextOrderID.Add(1) - 1

	s.mu.Lock()
	s.restingOrders[orderID] = req
	s.mu.Unlock()

	log.Printf("gateway-stub: accepted order (clientOrderId=%d, orderId=%d, userId=%s)",
		req.ClientOrderID, orderID, req.UserID)

	event := OrderEvent{
		Type: OrderEventNewOrderAck,
		Data: NewOrderAck{
			ClientOrderID: req.ClientOrderID,
			OrderID:       orderID,
			Success:       true,
		},
	}
	go s.onEvent(req.UserID, event)
}

// CancelOrder cancels a resting order and sends back a CancelOrderAck.
func (s *StubGatewayClient) CancelOrder(req CancelOrderRequest) {
	s.mu.Lock()
	order, exists := s.restingOrders[req.OrderID]
	if exists {
		delete(s.restingOrders, req.OrderID)
	}
	s.mu.Unlock()

	event := OrderEvent{
		Type: OrderEventCancelOrderAck,
		Data: CancelOrderAck{
			OrderID: req.OrderID,
			Success: exists,
			ErrorDescription: func() string {
				if !exists {
					return "order not found"
				}
				return ""
			}(),
		},
	}

	log.Printf("gateway-stub: cancel order (orderId=%d, success=%v)", req.OrderID, exists)
	go s.onEvent(order.UserID, event)
}

// SimulateFill generates a fill event for a resting order, as if two orders
// were matched. Sends the individual FillEvent to the user who owns the order.
func (s *StubGatewayClient) SimulateFill(orderID uint64, matchedPortion uint64, isComplete bool) {
	s.mu.Lock()
	order, exists := s.restingOrders[orderID]
	if isComplete {
		delete(s.restingOrders, orderID)
	}
	s.mu.Unlock()

	if !exists {
		log.Printf("gateway-stub: cannot fill unknown order %d", orderID)
		return
	}

	fillID := s.nextFillID.Add(1) - 1

	event := OrderEvent{
		Type: OrderEventFill,
		Data: FillEvent{
			FillEventID:    fillID,
			OrderID:        orderID,
			IsAggressor:    true,
			MatchedPortion: matchedPortion,
			IsComplete:     isComplete,
		},
	}

	log.Printf("gateway-stub: fill (orderId=%d, userId=%s, portion=%d, complete=%v)",
		orderID, order.UserID, matchedPortion, isComplete)
	go s.onEvent(order.UserID, event)
}
