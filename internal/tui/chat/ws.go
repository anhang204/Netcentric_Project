// [LUỒNG DEMO 5 & 7 - CLIENT WEBSOCKET CHAT CỦA TUI (/ws)]
// Quản lý 1 kết nối WebSocket hai chiều có xác thực JWT cho mỗi lần vào phòng chat.
// Tách riêng luồng đọc (run) và luồng ghi (writeMessages) thành 2 goroutine, tự đóng gọn khi Logout.
package chat

import (
	"context"
	"net/http"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gorilla/websocket"
)

// run kết nối tới /ws kèm Bearer JWT, bật writeMessages, chờ xác nhận "joined" trong 5s,
// rồi nhận tin nhắn liên tục đưa về UI loop cho tới khi rớt mạng, hết hạn token hoặc Logout.
func (s *Screen) run(ctx context.Context, cancel context.CancelFunc, out <-chan contract.ChatMessage) {
	defer cancel()
	feedback := "Chat disconnected. Select Join room to try again."
	defer s.queue(ctx, func() {
		s.room = ""
		s.feedback.SetText(feedback)
		if s.connection != nil {
			s.connection("Disconnected")
		}
	})
	// Bước 1: Mở kết nối WebSocket kèm header Bearer JWT (backend kiểm tra JWT TRƯỚC khi nâng cấp HTTP 101).
	header := http.Header{"Authorization": {"Bearer " + s.token}}
	dialer := websocket.Dialer{HandshakeTimeout: 5 * time.Second, Proxy: http.ProxyFromEnvironment}
	conn, response, err := dialer.DialContext(ctx, s.url, header)
	if err != nil {
		if response != nil {
			if response.StatusCode == http.StatusUnauthorized {
				feedback = "Sign in again to use chat."
			}
			if response.Body != nil {
				response.Body.Close()
			}
		}
		return
	}
	defer conn.Close()
	// Đóng socket ngay lập tức khi đổi phòng hoặc Logout hủy ctx để mở khóa lệnh ReadJSON đang block.
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	// Bước 2: Chạy goroutine ghi chuyên biệt (sẽ gửi ngay gói "join" đã xếp sẵn trong channel out).
	go writeMessages(ctx, conn, out)
	// Bước 3: Giới hạn khung đọc 4 KB và chờ tối đa 5s cho gói xác nhận "joined" từ server.
	conn.SetReadLimit(4096)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		var msg contract.ChatMessage
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}
		// Khi đã nhận "joined", gỡ read deadline để giữ phòng chat mở lâu dài đến khi hết hạn JWT.
		if msg.Type == "joined" {
			conn.SetReadDeadline(time.Time{})
		}
		s.queue(ctx, func() { s.show(msg) })
	}
}

// writeMessages là goroutine ghi duy nhất cho socket WebSocket này (write deadline 2s mỗi khung JSON).
func writeMessages(ctx context.Context, conn *websocket.Conn, out <-chan contract.ChatMessage) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-out:
			conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
			if conn.WriteJSON(msg) != nil {
				conn.Close()
				return
			}
		}
	}
}
