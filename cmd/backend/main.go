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
	tokens, err := accounts.NewTokens(os.Getenv("JWT_SECRET"))
	if err != nil {
		return err
	}
	db, err := store.Open(setting("USERS_DB_PATH", "data/users.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	catalog, err := catalogclient.New(setting("CATALOG_ADDR", "127.0.0.1:9092"), durationSetting("CATALOG_RPC_TIMEOUT", 2*time.Second))
	if err != nil {
		return err
	}
	defer catalog.Close()
	app := bootstrap.New(db, tokens, catalog)
	defer app.Close()
	discovery.RegisterRoutes(app.Router, catalog)
	udp, err := alerts.Start(setting("UDP_ADDR", "127.0.0.1:9091"), tokens.Verify)
	if err != nil {
		return err
	}
	defer udp.Close()
	releases.RegisterRoutes(app.Router, tokens, catalog, udp, os.Getenv("ADMIN_DEMO_KEY"))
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

	server := &http.Server{Handler: app.Router, ReadHeaderTimeout: 5 * time.Second}
	stopped := make(chan error, 2)
	go func() { stopped <- server.Serve(httpListener) }()
	go func() { stopped <- app.Progress.Serve(tcpListener) }()
	log.Printf("HTTP and WebSocket at %s, progress TCP at %s, alerts UDP at %s", httpListener.Addr(), tcpListener.Addr(), udp.Addr())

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
