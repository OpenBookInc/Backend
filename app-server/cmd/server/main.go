package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/openbook/app-server/internal/auth"
	"github.com/openbook/app-server/internal/config"
	"github.com/openbook/app-server/internal/gateway"
	"github.com/openbook/app-server/internal/handler"
	"github.com/openbook/app-server/internal/msglog"
	"github.com/openbook/app-server/internal/store"
	"github.com/openbook/app-server/internal/ws"
	common "github.com/openbook/protocols/gen"
	gwpb "github.com/openbook/protocols/gen/gateway"
	"github.com/openbook/shared/utils"
)

func uuidFromProto(id *common.UUID) utils.UUID {
	if id == nil {
		return utils.UUID{}
	}
	return utils.UUIDFromUint64(id.Upper, id.Lower)
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx := context.Background()
	db, err := store.New(ctx, cfg.PGHost, cfg.PGPort, cfg.PGDatabase, cfg.PGUser, cfg.PGPassword, cfg.PGKeyPath)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	k, err := keyfunc.NewDefault([]string{cfg.SupabaseJWKSURL})
	if err != nil {
		log.Fatalf("failed to create JWKS keyfunc: %v", err)
	}

	hub := ws.NewHub()
	go hub.Run()

	// Wire gateway events to WebSocket subscribers.
	onEvent := func(userID utils.UUID, gwMsg *gwpb.GatewayMessage) {
		var msgs []ws.ServerMessage

		switch ev := gwMsg.Event.(type) {
		case *gwpb.GatewayMessage_NewOrderAcknowledgement:
			ack := ev.NewOrderAcknowledgement
			if ack.Body == nil {
				return
			}
			orderID := uuidFromProto(ack.Body.OrderId)
			if ack.FallibleBase != nil && ack.FallibleBase.Success {
				msgs = append(msgs, ws.ServerMessage{
					Channel: ws.ChannelOrderUpdates,
					Type:    ws.MessageTypeNewOrderAcknowledgement,
					Data: ws.NewOrderAcknowledgementData{
						ClientOrderID: ack.Body.ClientOrderId,
						OrderID:       orderID,
					},
				})
			} else {
				errorDesc := ""
				if ack.FallibleBase != nil {
					errorDesc = ack.FallibleBase.ErrorDescription
				}
				msgs = append(msgs, ws.ServerMessage{
					Channel: ws.ChannelOrderUpdates,
					Type:    ws.MessageTypeNewOrderRejection,
					Data: ws.NewOrderRejectionData{
						ClientOrderID:    ack.Body.ClientOrderId,
						OrderID:          orderID,
						ErrorDescription: errorDesc,
					},
				})
			}

		case *gwpb.GatewayMessage_CancelOrderAcknowledgement:
			ack := ev.CancelOrderAcknowledgement
			if ack.Body == nil {
				return
			}
			orderID := uuidFromProto(ack.Body.OrderId)
			if ack.FallibleBase != nil && ack.FallibleBase.Success {
				msgs = append(msgs, ws.ServerMessage{
					Channel: ws.ChannelOrderUpdates,
					Type:    ws.MessageTypeCancelOrderAcknowledgement,
					Data: ws.CancelOrderAcknowledgementData{
						OrderID: orderID,
					},
				})
			} else {
				errorDesc := ""
				if ack.FallibleBase != nil {
					errorDesc = ack.FallibleBase.ErrorDescription
				}
				msgs = append(msgs, ws.ServerMessage{
					Channel: ws.ChannelOrderUpdates,
					Type:    ws.MessageTypeCancelOrderRejection,
					Data: ws.CancelOrderRejectionData{
						OrderID:          orderID,
						ErrorDescription: errorDesc,
					},
				})
			}

		case *gwpb.GatewayMessage_Match:
			match := ev.Match
			if match.Body == nil {
				return
			}
			for _, fe := range match.Body.FillEvents {
				msgs = append(msgs, ws.ServerMessage{
					Channel: ws.ChannelOrderUpdates,
					Type:    ws.MessageTypeFill,
					Data: ws.FillData{
						FillEventID:     uuidFromProto(fe.FillEventId),
						OrderID:         uuidFromProto(fe.OrderId),
						IsAggressor:     fe.IsAggressor,
						MatchedQuantity: match.Body.MatchedQuantity,
						MatchedPortion:  fe.MatchedPortion,
						IsComplete:      fe.IsComplete,
					},
				})
			}

		case *gwpb.GatewayMessage_Elimination:
			elim := ev.Elimination
			if elim.Body == nil {
				return
			}
			msgs = append(msgs, ws.ServerMessage{
				Channel: ws.ChannelOrderUpdates,
				Type:    ws.MessageTypeElimination,
				Data: ws.EliminationData{
					OrderID: uuidFromProto(elim.Body.OrderId),
				},
			})

		default:
			log.Printf("unhandled gateway event type: %T", gwMsg.Event)
			return
		}

		for _, msg := range msgs {
			raw, err := json.Marshal(msg)
			if err != nil {
				log.Printf("failed to marshal order event: %v", err)
				continue
			}
			hub.SendToUserChannel(userID, ws.ChannelOrderUpdates, raw)
		}
	}

	// Wire broadcast gateway events (not user-specific) to WebSocket subscribers.
	onBroadcast := func(gwMsg *gwpb.GatewayMessage) {
		switch ev := gwMsg.Event.(type) {
		case *gwpb.GatewayMessage_OrderPoolSnapshot:
			snap := ev.OrderPoolSnapshot
			if snap == nil || snap.SlateId == nil {
				return
			}

			slateID := uuidFromProto(snap.SlateId)

			legIDs := make([]utils.UUID, len(snap.LegSecurityIds))
			for i, id := range snap.LegSecurityIds {
				legIDs[i] = uuidFromProto(id)
			}

			lineupBooks := make([]ws.OrderPoolSnapshotLineupBook, len(snap.LineupBooks))
			for i, lb := range snap.LineupBooks {
				levels := make([]ws.OrderPoolSnapshotLevel, len(lb.Levels))
				for j, lv := range lb.Levels {
					orders := make([]ws.OrderPoolSnapshotOrder, len(lv.Orders))
					for k, o := range lv.Orders {
						orders[k] = ws.OrderPoolSnapshotOrder{
							QuantityRemaining: o.QuantityRemaining,
							ClientOrderID:     o.ClientOrderId,
						}
					}
					levels[j] = ws.OrderPoolSnapshotLevel{
						Portion: lv.Portion,
						Orders:  orders,
					}
				}
				lineupBooks[i] = ws.OrderPoolSnapshotLineupBook{
					IsOver: lb.IsOver,
					Levels: levels,
				}
			}

			msg := ws.ServerMessage{
				Channel: ws.Channel(string(ws.ChannelOrderPoolSnapshotPrefix) + slateID.String()),
				Type:    ws.MessageTypeOrderPoolSnapshot,
				Data: ws.OrderPoolSnapshotData{
					SlateID:        slateID,
					LegSecurityIDs: legIDs,
					LineupBooks:    lineupBooks,
					TotalUnits:     snap.TotalUnits,
				},
			}
			raw, err := json.Marshal(msg)
			if err != nil {
				log.Printf("failed to marshal order pool snapshot: %v", err)
				return
			}
			hub.SendToChannel(msg.Channel, raw)

		default:
			log.Printf("unhandled broadcast event type: %T", gwMsg.Event)
		}
	}

	gw, err := gateway.NewGRPCGatewayClient(ctx, cfg.GatewayHost, cfg.GatewayPort, onEvent, onBroadcast)
	if err != nil {
		log.Fatalf("failed to connect to gateway: %v", err)
	}

	// Sync active orders from the gateway before accepting traffic.
	// This populates the order→user mapping so that fills, eliminations, and
	// cancel acks for pre-existing orders are routed correctly.
	log.Println("syncing active orders from gateway...")
	if err := gw.SyncActiveOrders(ctx); err != nil {
		log.Fatalf("failed to sync active orders: %v", err)
	}
	log.Println("active order sync complete")

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(msglog.REST)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Public routes (no auth)
	r.Get("/health", handler.Health)
	r.Get("/api/v1/config", handler.AppConfig(cfg.SupabaseURL, cfg.SupabasePublishableKey))

	// WebSocket (auth via query param)
	r.Get("/ws", ws.HandleUpgrade(hub, k.Keyfunc))

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		// Public
		r.Get("/reference-data", handler.ReferenceData(db))
		r.Get("/games/{gameId}/markets", handler.Markets(db))
		r.Post("/request-for-quote", handler.PublishRFQ(hub))
		r.Post("/slates", handler.EnsureSlate(gw))

		// Authenticated
		r.Group(func(r chi.Router) {
			r.Use(auth.Middleware(k.Keyfunc))
			r.Get("/order-history", handler.OrderHistory(db))
			r.Post("/submit-order", handler.SubmitOrder(gw))
			r.Post("/cancel-order", handler.CancelOrder(gw))
		})
	})

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("app-server listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
