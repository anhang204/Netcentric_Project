// [LUỒNG DEMO 5 - HUB CHAT PHÒNG QUA WEBSOCKET (GET /ws TRÊN CỔNG :8080)]
// Chat hai chiều thời gian thực lưu trên RAM (reset khi khởi động lại backend).
// Các bất biến bảo mật & đồng thời:
//   - JWT đã được Gin middleware kiểm tra TRƯỚC khi nâng cấp HTTP 101 Upgrade
//   - Server kiểm tra thành viên phòng trên mọi gói chat (cách ly phòng chat)
//   - Server luôn ghi đè msg.Sender bằng username từ JWT (chống giả mạo danh tính)
//   - Mỗi socket có đúng 1 goroutine ghi riêng tuân thủ quy tắc single-writer của gorilla/websocket
package chat

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gorilla/websocket"
)

type client struct {
	conn     *websocket.Conn
	username string
	out      chan contract.ChatMessage
}

type Hub struct {
	mu       sync.Mutex
	rooms    map[*client]string
	closed   bool
	upgrader websocket.Upgrader
}

func New() *Hub {
	return &Hub{rooms: make(map[*client]string), upgrader: websocket.Upgrader{HandshakeTimeout: 3 * time.Second}}
}

// Handle nâng cấp kết nối HTTP đã xác thực lên WebSocket và chạy vòng lặp đọc tin nhắn.
func (h *Hub) Handle(w http.ResponseWriter, r *http.Request, user contract.Identity) {
	// Bước 1: Nâng cấp giao thức HTTP 101 Switching Protocols sang WebSocket.
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	// Bước 2: Giới hạn kích thước frame đọc (4 KB) và tự đóng kết nối đúng lúc JWT hết hạn.
	conn.SetReadLimit(4096)
	conn.SetReadDeadline(user.ExpiresAt)
	c := &client{conn: conn, username: user.Username, out: make(chan contract.ChatMessage, 16)}
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		conn.Close()
		return
	}
	// Lúc mới kết nối client chưa thuộc phòng nào (chuỗi rỗng) cho đến khi gửi lệnh "join".
	h.rooms[c] = ""
	h.mu.Unlock()
	defer h.remove(c)
	// Bước 3: Bật goroutine ghi chuyên biệt duy nhất cho kết nối WebSocket này.
	go h.write(c)
	// Bước 4: Đọc liên tục các khung JSON cho đến khi client ngắt, gửi lỗi hoặc hết hạn JWT.
	for {
		var msg contract.ChatMessage
		if err := conn.ReadJSON(&msg); err != nil || !user.ExpiresAt.After(time.Now()) {
			return
		}
		h.handleMessage(c, msg)
	}
}

// handleMessage kiểm tra lệnh join/chat dưới khóa h.mu và phát tin nhắn chặt chẽ trong đúng 1 phòng.
func (h *Hub) handleMessage(c *client, msg contract.ChatMessage) {
	h.mu.Lock()
	defer h.mu.Unlock()
	room, present := h.rooms[c]
	if !present {
		return
	}
	msg.Room = strings.TrimSpace(msg.Room)
	msg.Text = strings.TrimSpace(msg.Text)
	switch msg.Type {
	case "join":
		if msg.Room == "" || len(msg.Room) > 32 {
			h.send(c, contract.ChatMessage{Type: "error", Text: "Enter a room name of 1–32 bytes."})
			return
		}
		h.rooms[c] = msg.Room
		h.send(c, contract.ChatMessage{Type: "joined", Room: msg.Room})
	case "chat":
		// Chặn gửi tin nhắn nếu chưa join phòng hoặc gửi nhầm sang tên phòng khác.
		if room == "" || msg.Room != room {
			h.send(c, contract.ChatMessage{Type: "error", Text: "Join that room before sending messages."})
			return
		}
		if msg.Text == "" || len(msg.Text) > 500 {
			h.send(c, contract.ChatMessage{Type: "error", Text: "Enter a message of 1–500 bytes."})
			return
		}
		// Luôn ghi đè người gửi bằng username lấy từ JWT để chặn client giả mạo tên người khác.
		msg.Sender = c.username
		// Chỉ gửi cho các thành viên đang ở đúng cùng phòng đó (bao gồm echo lại người gửi).
		for other, otherRoom := range h.rooms {
			if room == otherRoom {
				h.send(other, msg)
			}
		}
	default:
		h.send(c, contract.ChatMessage{Type: "error", Text: "Unknown chat message type."})
	}
}

// Gọi dưới khóa h.mu. Gửi không chặn (select/default): nếu client quá chậm đầy buffer 16 sẽ bị ngắt để không làm kẹt cả hub.
func (h *Hub) send(c *client, msg contract.ChatMessage) {
	select {
	case c.out <- msg:
	default:
		h.removeLocked(c)
	}
}

// write rút lần lượt tin nhắn từ c.out để ghi tuần tự (gorilla/websocket cấm nhiều goroutine ghi song song 1 conn).
func (h *Hub) write(c *client) {
	defer h.remove(c)
	for msg := range c.out {
		c.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		if err := c.conn.WriteJSON(msg); err != nil {
			return
		}
	}
}

func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for c := range h.rooms {
		h.removeLocked(c)
	}
}

func (h *Hub) remove(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.removeLocked(c)
}

// removeLocked luôn chạy dưới khóa h.mu nên delete(rooms) + close(out) không bao giờ đụng độ với send().
func (h *Hub) removeLocked(c *client) {
	if _, present := h.rooms[c]; present {
		delete(h.rooms, c)
		close(c.out)
		c.conn.Close()
	}
}
