// [DEMO FLOW 0 - STARTUP: STEP 1/3 - CATALOG gRPC PROCESS]
// Independent process owning catalog.db (30 seeded manga + chapter totals).
// Starts first on loopback (127.0.0.1:9092). Only the Gin backend dials this service.
package main

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"os/signal"

	"github.com/anhang204/Netcentric_Project/gen/catalogpb"
	"github.com/anhang204/Netcentric_Project/internal/catalog"
	"google.golang.org/grpc"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Step 1: Resolve gRPC listen address (default loopback 127.0.0.1:9092, never exposed to LAN clients).
	address := setting("CATALOG_ADDR", "127.0.0.1:9092")
	// Step 2: Open catalog SQLite DB; creates schema and seeds 30 manga once if empty.
	db, err := catalog.Open(setting("CATALOG_DB_PATH", "data/catalog.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	// Step 3: Open TCP listener and register the Protobuf CatalogService implementation.
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	server := grpc.NewServer()
	catalogpb.RegisterCatalogServiceServer(server, catalog.NewService(db))
	// Step 4: Serve gRPC requests in a background goroutine so main can watch Ctrl+C.
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	log.Printf("Catalog gRPC listening at %s", listener.Addr())

	// Step 5: Wait for Ctrl+C (os.Interrupt) and finish in-flight RPCs gracefully before closing DB.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	select {
	case <-ctx.Done():
		server.GracefulStop()
		return nil
	case err := <-serveErr:
		server.Stop()
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		return err
	}
}

func setting(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
