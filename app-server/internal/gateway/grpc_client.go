package gateway

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"log"
	"sync"

	common "github.com/openbook/protocols/gen"
	gwpb "github.com/openbook/protocols/gen/gateway"

	"github.com/openbook/shared/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// EventHandler is called when the gateway sends an event to a specific user.
// The proto GatewayMessage is passed directly; the receiver handles conversion.
type EventHandler func(userID utils.UUID, msg *gwpb.GatewayMessage)

// BroadcastHandler is called when the gateway sends an event that should be
// broadcast to all interested subscribers (not targeted at a single user).
type BroadcastHandler func(msg *gwpb.GatewayMessage)

// GRPCGatewayClient connects to the matching-engine-gateway via a single
// bidirectional gRPC stream. One goroutine drains sendChan; one goroutine
// dispatches received messages. Slate requests use request_id correlation.
type GRPCGatewayClient struct {
	stream   gwpb.GatewayServerService_CreateTradeStreamClient
	sendChan chan *gwpb.BackendMessage

	onEvent     EventHandler
	onBroadcast BroadcastHandler

	// pendingSlate maps request_id (string) → buffered chan *gwpb.SlateDefinition
	pendingSlate sync.Map

	// pendingOrders tracks submitted orders awaiting ack.
	// Key: "userID:clientOrderID" (string) → Value: utils.UUID (userID)
	pendingOrders sync.Map

	// activeOrders tracks acked orders for routing subsequent events.
	// Key: orderID string → Value: utils.UUID (userID)
	activeOrders sync.Map

	// syncDone is signaled when the order pool sync completes.
	// Non-nil only during an active SyncActiveOrders call.
	syncDone      chan struct{}
	syncRemaining int64 // snapshots still expected; accessed atomically via syncMu
	syncMu        sync.Mutex

	ctx    context.Context
	cancel context.CancelFunc
}

// NewGRPCGatewayClient dials the gateway and starts the send/receive goroutines.
func NewGRPCGatewayClient(ctx context.Context, host, port string, onEvent EventHandler, onBroadcast BroadcastHandler) (*GRPCGatewayClient, error) {
	target := fmt.Sprintf("%s:%s", host, port)
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("grpc dial %s: %w", target, err)
	}

	svcClient := gwpb.NewGatewayServerServiceClient(conn)

	streamCtx, cancel := context.WithCancel(ctx)
	stream, err := svcClient.CreateTradeStream(streamCtx)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("create trade stream: %w", err)
	}

	c := &GRPCGatewayClient{
		stream:      stream,
		sendChan:    make(chan *gwpb.BackendMessage, 256),
		onEvent:     onEvent,
		onBroadcast: onBroadcast,
		ctx:         streamCtx,
		cancel:      cancel,
	}

	go c.sendLoop()
	go c.recvLoop()

	return c, nil
}

// SubmitOrder enqueues a new order on the stream.
func (c *GRPCGatewayClient) SubmitOrder(req NewOrderRequest) {
	pendingKey := fmt.Sprintf("%s:%d", req.UserID, req.ClientOrderID)
	c.pendingOrders.Store(pendingKey, req.UserID)

	legs := make([]*gwpb.NewOrder_Body_Leg, len(req.Legs))
	for i, leg := range req.Legs {
		legs[i] = &gwpb.NewOrder_Body_Leg{
			LegSecurityId: uuidToCommonProto(leg.LegSecurityID),
			IsOver:        leg.IsOver,
		}
	}
	msg := &gwpb.BackendMessage{
		Msg: &gwpb.BackendMessage_NewOrder{
			NewOrder: &gwpb.NewOrder{
				Body: &gwpb.NewOrder_Body{
					UserId:        uuidToCommonProto(req.UserID),
					ClientOrderId: req.ClientOrderID,
					Legs:          legs,
					OrderType:     common.OrderType(req.OrderType),
					Portion:       req.Portion,
					Quantity:      req.Quantity,
				},
			},
		},
	}
	c.enqueue(msg)
}

// CancelOrder enqueues a cancel request on the stream.
func (c *GRPCGatewayClient) CancelOrder(req CancelOrderRequest) {
	msg := &gwpb.BackendMessage{
		Msg: &gwpb.BackendMessage_CancelOrder{
			CancelOrder: &gwpb.CancelOrder{
				Body: &gwpb.CancelOrder_Body{
					OrderId: uuidToCommonProto(req.OrderID),
				},
			},
		},
	}
	c.enqueue(msg)
}

// EnsureSlate sends a SlateDefinitionRequest and waits for the correlated response.
func (c *GRPCGatewayClient) EnsureSlate(ctx context.Context, marketIDs []utils.UUID) (SlateDefinition, error) {
	var requestIDBytes [16]byte
	if _, err := rand.Read(requestIDBytes[:]); err != nil {
		return SlateDefinition{}, fmt.Errorf("generate request id: %w", err)
	}
	requestID := utils.UUID(requestIDBytes)

	ch := make(chan *gwpb.SlateDefinition, 1)
	c.pendingSlate.Store(requestID.String(), ch)
	defer c.pendingSlate.Delete(requestID.String())

	legIDs := make([]*common.UUID, len(marketIDs))
	for i, id := range marketIDs {
		legIDs[i] = uuidToCommonProto(id)
	}

	msg := &gwpb.BackendMessage{
		Msg: &gwpb.BackendMessage_SlateDefinitionRequest{
			SlateDefinitionRequest: &gwpb.SlateDefinitionRequest{
				Body: &gwpb.SlateDefinitionRequest_Body{
					RequestId:      uuidToCommonProto(requestID),
					LegSecurityIds: legIDs,
				},
			},
		},
	}

	select {
	case c.sendChan <- msg:
	case <-ctx.Done():
		return SlateDefinition{}, ctx.Err()
	}

	select {
	case def := <-ch:
		if def.FallibleBase != nil && !def.FallibleBase.Success {
			return SlateDefinition{}, fmt.Errorf("slate definition failed: %s", def.FallibleBase.ErrorDescription)
		}
		return convertSlateDefinition(def.Body), nil
	case <-ctx.Done():
		return SlateDefinition{}, ctx.Err()
	}
}

// SyncActiveOrders sends an OrderPoolSyncRequest and blocks until the gateway
// has sent all current pool snapshots. Each order in the snapshots is registered
// in activeOrders so that subsequent fills/eliminations can be routed to the
// correct user. This must be called before the HTTP server starts accepting
// traffic.
func (c *GRPCGatewayClient) SyncActiveOrders(ctx context.Context) error {
	c.syncMu.Lock()
	c.syncDone = make(chan struct{})
	c.syncRemaining = -1 // indicates waiting for OrderPoolSyncResponse
	c.syncMu.Unlock()

	msg := &gwpb.BackendMessage{
		Msg: &gwpb.BackendMessage_OrderPoolSyncRequest{
			OrderPoolSyncRequest: &gwpb.OrderPoolSyncRequest{
				Body: &gwpb.OrderPoolSyncRequest_Body{},
			},
		},
	}

	select {
	case c.sendChan <- msg:
	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case <-c.syncDone:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *GRPCGatewayClient) enqueue(msg *gwpb.BackendMessage) {
	select {
	case c.sendChan <- msg:
	case <-c.ctx.Done():
	}
}

func (c *GRPCGatewayClient) sendLoop() {
	for {
		select {
		case msg := <-c.sendChan:
			if err := c.stream.Send(msg); err != nil {
				log.Printf("grpc-gateway: send error: %v", err)
				c.cancel()
				return
			}
		case <-c.ctx.Done():
			return
		}
	}
}

func (c *GRPCGatewayClient) recvLoop() {
	for {
		msg, err := c.stream.Recv()
		if err != nil {
			if err != io.EOF {
				log.Printf("grpc-gateway: recv error: %v", err)
			}
			c.cancel()
			return
		}
		c.dispatch(msg)
	}
}

func (c *GRPCGatewayClient) dispatch(msg *gwpb.GatewayMessage) {
	switch ev := msg.Event.(type) {
	case *gwpb.GatewayMessage_NewOrderAcknowledgement:
		c.dispatchNewOrderAck(msg, ev.NewOrderAcknowledgement)

	case *gwpb.GatewayMessage_CancelOrderAcknowledgement:
		c.dispatchCancelOrderAck(msg, ev.CancelOrderAcknowledgement)

	case *gwpb.GatewayMessage_Match:
		c.dispatchMatch(msg, ev.Match)

	case *gwpb.GatewayMessage_Elimination:
		c.dispatchElimination(msg, ev.Elimination)

	case *gwpb.GatewayMessage_OrderPoolSyncResponse:
		resp := ev.OrderPoolSyncResponse
		if resp == nil {
			return
		}
		c.syncMu.Lock()
		if resp.NumberOfSnapshots == 0 && c.syncDone != nil {
			// No snapshots to receive — sync is immediately complete.
			close(c.syncDone)
			c.syncDone = nil
		} else {
			c.syncRemaining = int64(resp.NumberOfSnapshots)
		}
		c.syncMu.Unlock()
		log.Printf("grpc-gateway: order pool sync response (numberOfSnapshots=%d)", resp.NumberOfSnapshots)

	case *gwpb.GatewayMessage_OrderPoolSnapshot:
		snap := ev.OrderPoolSnapshot
		if snap == nil || snap.SlateId == nil {
			return
		}

		// Extract active order→user mappings from the snapshot.
		c.extractActiveOrdersFromSnapshot(snap)

		log.Printf("grpc-gateway: order pool snapshot (slateId=%s, lineupBooks=%d)",
			uuidFromCommonProto(snap.SlateId), len(snap.LineupBooks))

		// If this snapshot is part of a startup sync, track progress.
		c.syncMu.Lock()
		if c.syncRemaining > 0 {
			c.syncRemaining--
			if c.syncRemaining == 0 && c.syncDone != nil {
				close(c.syncDone)
				c.syncDone = nil
			}
			c.syncMu.Unlock()
			return // Don't broadcast sync snapshots — they are for internal state only.
		}
		c.syncMu.Unlock()

		c.onBroadcast(msg)

	case *gwpb.GatewayMessage_SlateDefinition:
		def := ev.SlateDefinition
		if def == nil || def.Body == nil || def.Body.RequestId == nil {
			return
		}
		reqKey := uuidFromCommonProto(def.Body.RequestId).String()
		if v, ok := c.pendingSlate.Load(reqKey); ok {
			ch := v.(chan *gwpb.SlateDefinition)
			select {
			case ch <- def:
			default:
			}
		}

	default:
		log.Printf("grpc-gateway: unhandled message type")
	}
}

// extractActiveOrdersFromSnapshot walks every order in the snapshot and
// registers it in activeOrders (orderID → userID) so that subsequent
// fills, eliminations, and cancel acks can be routed to the correct user.
func (c *GRPCGatewayClient) extractActiveOrdersFromSnapshot(snap *gwpb.OrderPoolSnapshot) {
	for _, lb := range snap.LineupBooks {
		for _, lv := range lb.Levels {
			for _, o := range lv.Orders {
				orderID := uuidFromCommonProto(o.OrderId)
				userID := uuidFromCommonProto(o.UserId)
				c.activeOrders.Store(orderID.String(), userID)
			}
		}
	}
}

func (c *GRPCGatewayClient) dispatchNewOrderAck(msg *gwpb.GatewayMessage, ack *gwpb.NewOrderAcknowledgement) {
	if ack.Body == nil {
		return
	}

	userID := uuidFromCommonProto(ack.Body.UserId)
	orderID := uuidFromCommonProto(ack.Body.OrderId)
	success := ack.FallibleBase != nil && ack.FallibleBase.Success

	// Clean up pending order, register as active.
	pendingKey := fmt.Sprintf("%s:%d", userID, ack.Body.ClientOrderId)
	c.pendingOrders.Delete(pendingKey)
	if success {
		c.activeOrders.Store(orderID.String(), userID)
	}

	log.Printf("grpc-gateway: new order ack (clientOrderId=%d, orderId=%s, userId=%s, success=%v)",
		ack.Body.ClientOrderId, orderID, userID, success)

	c.onEvent(userID, msg)
}

func (c *GRPCGatewayClient) dispatchCancelOrderAck(msg *gwpb.GatewayMessage, ack *gwpb.CancelOrderAcknowledgement) {
	if ack.Body == nil {
		return
	}

	orderID := uuidFromCommonProto(ack.Body.OrderId)
	success := ack.FallibleBase != nil && ack.FallibleBase.Success

	v, ok := c.activeOrders.Load(orderID.String())
	if !ok {
		log.Printf("grpc-gateway: cancel ack for unknown order %s", orderID)
		return
	}
	userID := v.(utils.UUID)

	if success {
		c.activeOrders.Delete(orderID.String())
	}

	log.Printf("grpc-gateway: cancel order ack (orderId=%s, userId=%s, success=%v)", orderID, userID, success)

	c.onEvent(userID, msg)
}

func (c *GRPCGatewayClient) dispatchMatch(msg *gwpb.GatewayMessage, match *gwpb.Match) {
	if match.Body == nil {
		return
	}

	// Group fill events by user, update active orders.
	userFills := make(map[string]*gwpb.Match_Body)
	userIDs := make(map[string]utils.UUID)
	for _, fe := range match.Body.FillEvents {
		orderID := uuidFromCommonProto(fe.OrderId)

		v, ok := c.activeOrders.Load(orderID.String())
		if !ok {
			log.Printf("grpc-gateway: fill for unknown order %s", orderID)
			continue
		}
		uid := v.(utils.UUID)
		key := uid.String()
		userIDs[key] = uid

		if userFills[key] == nil {
			userFills[key] = &gwpb.Match_Body{
				MatchedQuantity: match.Body.MatchedQuantity,
			}
		}
		userFills[key].FillEvents = append(userFills[key].FillEvents, fe)

		if fe.IsComplete {
			c.activeOrders.Delete(orderID.String())
		}

		log.Printf("grpc-gateway: fill (orderId=%s, userId=%s, matchedQuantity=%d, matchedPortion=%d, complete=%v)",
			orderID, uid, match.Body.MatchedQuantity, fe.MatchedPortion, fe.IsComplete)
	}

	// Send each user only their own fill events.
	for key, userID := range userIDs {
		perUserMsg := &gwpb.GatewayMessage{
			Event: &gwpb.GatewayMessage_Match{
				Match: &gwpb.Match{
					Body: userFills[key],
				},
			},
		}
		c.onEvent(userID, perUserMsg)
	}
}

func (c *GRPCGatewayClient) dispatchElimination(msg *gwpb.GatewayMessage, elim *gwpb.OrderElimination) {
	if elim.Body == nil {
		return
	}

	orderID := uuidFromCommonProto(elim.Body.OrderId)

	v, ok := c.activeOrders.Load(orderID.String())
	if !ok {
		log.Printf("grpc-gateway: elimination for unknown order %s", orderID)
		return
	}
	userID := v.(utils.UUID)

	c.activeOrders.Delete(orderID.String())

	log.Printf("grpc-gateway: elimination (orderId=%s, userId=%s)", orderID, userID)

	c.onEvent(userID, msg)
}

// uuidToCommonProto converts a utils.UUID to the proto common.UUID.
func uuidToCommonProto(id utils.UUID) *common.UUID {
	return &common.UUID{Upper: id.Upper(), Lower: id.Lower()}
}

// uuidFromCommonProto converts a proto common.UUID to utils.UUID.
func uuidFromCommonProto(id *common.UUID) utils.UUID {
	if id == nil {
		return utils.UUID{}
	}
	return utils.UUIDFromUint64(id.Upper, id.Lower)
}

func convertSlateDefinition(body *gwpb.SlateDefinition_Body) SlateDefinition {
	legIDs := make([]utils.UUID, len(body.LegSecurityIds))
	for i, id := range body.LegSecurityIds {
		legIDs[i] = uuidFromCommonProto(id)
	}
	lineups := make([]SlateLineup, len(body.Lineups))
	for i, lu := range body.Lineups {
		lineups[i] = SlateLineup{
			LineupID: uuidFromCommonProto(lu.LineupId),
			IsOver:   lu.IsOver,
		}
	}
	return SlateDefinition{
		SlateID:        uuidFromCommonProto(body.SlateId),
		LegSecurityIDs: legIDs,
		TotalUnits:     body.TotalUnits,
		Lineups:        lineups,
	}
}
