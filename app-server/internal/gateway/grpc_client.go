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

// GRPCGatewayClient connects to the matching-engine-gateway via a single
// bidirectional gRPC stream. One goroutine drains sendChan; one goroutine
// dispatches received messages. Slate requests use request_id correlation.
type GRPCGatewayClient struct {
	stream   gwpb.GatewayServerService_CreateTradeStreamClient
	sendChan chan *gwpb.BackendMessage

	onEvent EventHandler

	// pendingSlate maps request_id (string) → buffered chan *gwpb.SlateDefinition
	pendingSlate sync.Map

	ctx    context.Context
	cancel context.CancelFunc
}

// NewGRPCGatewayClient dials the gateway and starts the send/receive goroutines.
func NewGRPCGatewayClient(ctx context.Context, host, port string, onEvent EventHandler) (*GRPCGatewayClient, error) {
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
		stream:   stream,
		sendChan: make(chan *gwpb.BackendMessage, 256),
		onEvent:  onEvent,
		ctx:      streamCtx,
		cancel:   cancel,
	}

	go c.sendLoop()
	go c.recvLoop()

	return c, nil
}

// SubmitOrder enqueues a new order on the stream.
func (c *GRPCGatewayClient) SubmitOrder(req NewOrderRequest) {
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
		ack := ev.NewOrderAcknowledgement
		if ack.Body == nil {
			return
		}
		userID := uuidFromCommonProto(ack.Body.OrderId) // placeholder: no user_id in ack
		_ = userID
		// The ack doesn't carry user_id, so we cannot route it to a specific user here.
		// This is handled at a higher level by the caller tracking clientOrderId→userId.
		// For now log and skip.
		log.Printf("grpc-gateway: new order ack (clientOrderId=%d)", ack.Body.ClientOrderId)

	case *gwpb.GatewayMessage_CancelOrderAcknowledgement:
		log.Printf("grpc-gateway: cancel order ack")

	case *gwpb.GatewayMessage_Match:
		log.Printf("grpc-gateway: match received")

	case *gwpb.GatewayMessage_Elimination:
		log.Printf("grpc-gateway: elimination received")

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
