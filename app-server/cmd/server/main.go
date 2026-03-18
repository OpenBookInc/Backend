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
	"github.com/openbook/shared/utils"
)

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
	onEvent := func(userID utils.UUID, event gateway.OrderEvent) {
		msg := ws.ServerMessage{
			Channel: ws.ChannelOrderUpdates,
			Type:    ws.MessageType(event.Type),
			Data:    event.Data,
		}
		raw, err := json.Marshal(msg)
		if err != nil {
			log.Printf("failed to marshal order event: %v", err)
			return
		}
		hub.SendToUserChannel(userID, ws.ChannelOrderUpdates, raw)
	}

	gw, err := gateway.NewGRPCGatewayClient(ctx, cfg.GatewayHost, cfg.GatewayPort, onEvent)
	if err != nil {
		log.Fatalf("failed to connect to gateway: %v", err)
	}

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
			r.Post("/submit-order", handler.SubmitOrder())
		})
	})

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("app-server listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
