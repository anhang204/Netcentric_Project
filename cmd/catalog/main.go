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
	address := setting("CATALOG_ADDR", "127.0.0.1:9092")
	db, err := catalog.Open(setting("CATALOG_DB_PATH", "data/catalog.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	server := grpc.NewServer()
	catalogpb.RegisterCatalogServiceServer(server, catalog.NewService(db))
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	log.Printf("Catalog gRPC listening at %s", listener.Addr())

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
