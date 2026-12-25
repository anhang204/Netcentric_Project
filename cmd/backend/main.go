// [DEMO FLOW 0 - STARTUP: STEP 2/3 - BACKEND PROCESS]
// Central server process owning users.db and serving 4 external protocols:
//   - HTTP REST + WebSocket chat (:8080)
//   - Raw TCP progress sync (:9090)
//   - UDP release alerts (:9091)
// Also acts as the sole gRPC client calling the separate Catalog process (:9092).
package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/backend/accounts"
	"github.com/anhang204/Netcentric_Project/internal/backend/alerts"
	"github.com/anhang204/Netcentric_Project/internal/backend/bootstrap"
	"github.com/anhang204/Netcentric_Project/internal/backend/catalogclient"
	"github.com/anhang204/Netcentric_Project/internal/backend/discovery"
	"github.com/anhang204/Netcentric_Project/internal/backend/releases"
	"github.com/anhang204/Netcentric_Project/internal/backend/store"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Step 1: Validate JWT_SECRET (>= 32 bytes for HS256). Fails fast on misconfiguration.
	tokens, err := accounts.NewTokens(os.Getenv("JWT_SECRET"))
	if err != nil {
		return err
	}
	// Step 2: Open backend SQLite DB (users + user_library tables, foreign keys ON, serialized writes).
	db, err := store.Open(setting("USERS_DB_PATH", "data/users.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	// Step 3: Create lazy gRPC client to Catalog (:9092) with per-RPC deadline (default 2s).
	// Backend can still start even if Catalog is offline; calls fail with bounded HTTP 503.
	catalog, err := catalogclient.New(setting("CATALOG_ADDR", "127.0.0.1:9092"), durationSetting("CATALOG_RPC_TIMEOUT", 2*time.Second))
	if err != nil {
		return err
	}
	defer catalog.Close()
	// Step 4: Wire core Gin routes (health, auth, library, /ws) plus TCP Progress & WS Chat hubs.
	app := bootstrap.New(db, tokens, catalog)
	defer app.Close()
	// Step 5: Attach discovery routes (GET /api/manga, GET /api/manga/:id -> gRPC Catalog).
	discovery.RegisterRoutes(app.Router, catalog)
	// Step 6: Start UDP listener (:9091) in background goroutine for release alert subscriptions.
	udp, err := alerts.Start(setting("UDP_ADDR", "127.0.0.1:9091"), tokens.Verify)
	if err != nil {
		return err
	}
	defer udp.Close()
	// Step 7: Attach protected admin release route (POST /api/admin/manga/:id/release -> gRPC + UDP).
	releases.RegisterRoutes(app.Router, tokens, catalog, udp, os.Getenv("ADMIN_DEMO_KEY"))
	// Step 8: Bind TCP listeners for HTTP/WS (:8080) and raw TCP progress push (:9090).
	httpListener, err := net.Listen("tcp", setting("API_ADDR", "127.0.0.1:8080"))
	if err != nil {
		return err
	}
	defer httpListener.Close()
	tcpListener, err := net.Listen("tcp", setting("TCP_ADDR", "127.0.0.1:9090"))
	if err != nil {
		return err
	}
	defer tcpListener.Close()

	// Step 9: Serve HTTP/WS and raw TCP concurrently; ReadHeaderTimeout guards against Slowloris.
	server := &http.Server{Handler: app.Router, ReadHeaderTimeout: 5 * time.Second}
	stopped := make(chan error, 2)
	go func() { stopped <- server.Serve(httpListener) }()
	go func() { stopped <- app.Progress.Serve(tcpListener) }()
	log.Printf("HTTP and WebSocket at %s, progress TCP at %s, alerts UDP at %s", httpListener.Addr(), tcpListener.Addr(), udp.Addr())

	// Step 10: Block until Ctrl+C or listener failure, then gracefully shut down HTTP (3s budget)
	// and let defers close listeners, TCP/WS hubs, UDP socket, gRPC channel, and SQLite DB.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	select {
	case <-ctx.Done():
	case err = <-stopped:
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	shutdownErr := server.Shutdown(shutdown)
	if err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
		return err
	}
	return shutdownErr
}

func setting(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func durationSetting(name string, fallback time.Duration) time.Duration {
	if value := os.Getenv(name); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil && parsed > 0 {
			return parsed
		}
	}
	return fallback
}
