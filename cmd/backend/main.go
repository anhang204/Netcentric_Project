// [LUỒNG DEMO 0 - KHỞI ĐỘNG: BƯỚC 2/3 - TIẾN TRÌNH BACKEND]
// Máy chủ trung tâm sở hữu users.db và phục vụ 4 giao thức ra bên ngoài:
//   - HTTP REST + WebSocket chat (:8080)
//   - Raw TCP đồng bộ tiến độ đọc (:9090)
//   - UDP phát thông báo ra chapter mới (:9091)
// Đồng thời là gRPC client duy nhất gọi sang tiến trình Catalog (:9092).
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
	// Bước 1: Kiểm tra JWT_SECRET (bắt buộc >= 32 bytes cho HS256). Báo lỗi ngay nếu cấu hình yếu.
	tokens, err := accounts.NewTokens(os.Getenv("JWT_SECRET"))
	if err != nil {
		return err
	}
	// Bước 2: Mở SQLite DB của backend (bảng users + user_library, bật khóa ngoại, tuần tự hóa thao tác ghi).
	db, err := store.Open(setting("USERS_DB_PATH", "data/users.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	// Bước 3: Khởi tạo gRPC client kết nối lười (lazy dial) tới Catalog (:9092) với timeout mỗi RPC (mặc định 2s).
	// Nhờ lazy dial, backend vẫn start bình thường kể cả khi Catalog đang tắt; các lệnh cần Catalog sẽ trả HTTP 503.
	catalog, err := catalogclient.New(setting("CATALOG_ADDR", "127.0.0.1:9092"), durationSetting("CATALOG_RPC_TIMEOUT", 2*time.Second))
	if err != nil {
		return err
	}
	defer catalog.Close()
	// Bước 4: Gắn các route cốt lõi trên Gin (health, auth, library, /ws) cùng 2 hub in-memory (TCP Progress & WS Chat).
	app := bootstrap.New(db, tokens, catalog)
	defer app.Close()
	// Bước 5: Gắn route tìm kiếm/chi tiết truyện (GET /api/manga, GET /api/manga/:id -> gRPC Catalog).
	discovery.RegisterRoutes(app.Router, catalog)
	// Bước 6: Khởi chạy UDP server (:9091) ở goroutine nền để tiếp nhận đăng ký nhận thông báo chapter mới.
	udp, err := alerts.Start(setting("UDP_ADDR", "127.0.0.1:9091"), tokens.Verify)
	if err != nil {
		return err
	}
	defer udp.Close()
	// Bước 7: Gắn route phát hành chapter mới cho admin (POST /api/admin/manga/:id/release -> gRPC + UDP).
	releases.RegisterRoutes(app.Router, tokens, catalog, udp, os.Getenv("ADMIN_DEMO_KEY"))
	// Bước 8: Mở 2 TCP listener cho HTTP/WS (:8080) và luồng đẩy tiến độ raw TCP (:9090).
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

	// Bước 9: Chạy song song HTTP/WS và TCP Hub; ReadHeaderTimeout 5s giúp chống tấn công giữ kết nối Slowloris.
	server := &http.Server{Handler: app.Router, ReadHeaderTimeout: 5 * time.Second}
	stopped := make(chan error, 2)
	go func() { stopped <- server.Serve(httpListener) }()
	go func() { stopped <- app.Progress.Serve(tcpListener) }()
	log.Printf("HTTP and WebSocket at %s, progress TCP at %s, alerts UDP at %s", httpListener.Addr(), tcpListener.Addr(), udp.Addr())

	// Bước 10: Chờ Ctrl+C hoặc lỗi listener, tắt HTTP mượt trong tối đa 3s rồi các lệnh defer tự đóng
	// lần lượt listener, TCP/WS hub, UDP socket, kênh gRPC và SQLite DB.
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
