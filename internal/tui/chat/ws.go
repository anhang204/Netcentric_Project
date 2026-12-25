// [DEMO FLOW 5 & 7 - TUI WEBSOCKET CHAT CLIENT (/ws)]
// Manages one authenticated full-duplex WebSocket connection per room join.
// Separates reading (run) and writing (writeMessages) into two goroutines, and closes cleanly on Logout.
package chat

import (
	"context"
	"net/http"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gorilla/websocket"
)

// run dials /ws with Bearer JWT, starts writeMessages, verifies the "joined" reply within 5s,
// and streams room messages back to the TUI event loop until disconnect, token expiry, or Logout.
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
	// Step 1: Dial WebSocket upgrade carrying Bearer JWT (server verifies JWT before HTTP 101 Upgrade).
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
	// Close socket immediately when room switches or Logout cancels ctx, unblocking ReadJSON.
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	// Step 2: Launch dedicated writer goroutine (immediately sends the pre-queued "join" message).
	go writeMessages(ctx, conn, out)
	// Step 3: Bound frame size (4 KB) and wait at most 5s for the server's "joined" confirmation.
	conn.SetReadLimit(4096)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		var msg contract.ChatMessage
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}
		// Once room join is confirmed, clear read deadline so idle room sessions stay open until JWT expiry.
		if msg.Type == "joined" {
			conn.SetReadDeadline(time.Time{})
		}
		s.queue(ctx, func() { s.show(msg) })
	}
}

// writeMessages is the sole writer for this WebSocket conn (2s write deadline per JSON frame).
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
