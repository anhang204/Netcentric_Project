// [LUỒNG DEMO 0 - KHỞI ĐỘNG: BƯỚC 1/3 - TIẾN TRÌNH CATALOG gRPC]
// Tiến trình độc lập sở hữu riêng file catalog.db (30 truyện seed + tổng số chapter).
// Khởi chạy đầu tiên trên loopback (127.0.0.1:9092). Chỉ Gin backend mới gọi tới service này.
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
	// Bước 1: Lấy địa chỉ lắng nghe gRPC (mặc định loopback 127.0.0.1:9092, không mở ra LAN cho client).
	address := setting("CATALOG_ADDR", "127.0.0.1:9092")
	// Bước 2: Mở catalog SQLite DB; tự tạo bảng và seed 30 truyện đúng 1 lần nếu DB trống.
	db, err := catalog.Open(setting("CATALOG_DB_PATH", "data/catalog.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	// Bước 3: Mở TCP listener và đăng ký CatalogService (sinh từ proto/catalog.proto) lên gRPC server.
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	server := grpc.NewServer()
	catalogpb.RegisterCatalogServiceServer(server, catalog.NewService(db))
	// Bước 4: Chạy server.Serve ở goroutine nền để hàm main còn lắng nghe tín hiệu Ctrl+C.
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	log.Printf("Catalog gRPC listening at %s", listener.Addr())

	// Bước 5: Chờ Ctrl+C (os.Interrupt) rồi gọi GracefulStop để hoàn tất các RPC đang xử lý dở trước khi đóng DB.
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
