// [DEMO FLOW 5 - WEBSOCKET ROOM CHAT HUB (GET /ws on :8080)]
// Full-duplex room discussion held in memory (messages reset on backend restart).
// Security invariants:
//   - JWT verified by Gin middleware BEFORE HTTP 101 Upgrade
//   - Server enforces room membership on every chat send (room isolation)
//   - Server overwrites msg.Sender from the verified JWT username (anti-spoofing)
//   - One dedicated writer goroutine per socket obeys gorilla/websocket single-writer rule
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

// Handle upgrades an already-authenticated HTTP request to WebSocket and runs its read loop.
func (h *Hub) Handle(w http.ResponseWriter, r *http.Request, user contract.Identity) {
	// Step 1: Perform HTTP 101 Switching Protocols upgrade.
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	// Step 2: Cap incoming frame size (4 KB) and auto-close when JWT expires.
	conn.SetReadLimit(4096)
	conn.SetReadDeadline(user.ExpiresAt)
	c := &client{conn: conn, username: user.Username, out: make(chan contract.ChatMessage, 16)}
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		conn.Close()
		return
	}
	// Client starts unjoined (empty room) until it sends a valid "join" message.
	h.rooms[c] = ""
	h.mu.Unlock()
	defer h.remove(c)
	// Step 3: Start the single dedicated writer goroutine for this WebSocket connection.
	go h.write(c)
	// Step 4: Read JSON frames until client disconnects, sends invalid data, or JWT expires.
	for {
		var msg contract.ChatMessage
		if err := conn.ReadJSON(&msg); err != nil || !user.ExpiresAt.After(time.Now()) {
			return
		}
		h.handleMessage(c, msg)
	}
}

// handleMessage validates join/chat actions under h.mu and broadcasts strictly within one room.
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
		// Reject sends before joining or targeting a room the client has not joined.
		if room == "" || msg.Room != room {
			h.send(c, contract.ChatMessage{Type: "error", Text: "Join that room before sending messages."})
			return
		}
		if msg.Text == "" || len(msg.Text) > 500 {
			h.send(c, contract.ChatMessage{Type: "error", Text: "Enter a message of 1–500 bytes."})
			return
		}
		// Overwrite sender from JWT identity so clients cannot spoof another username.
		msg.Sender = c.username
		// Fan out only to members currently in the exact same room (including echo to sender).
		for other, otherRoom := range h.rooms {
			if room == otherRoom {
				h.send(other, msg)
			}
		}
	default:
		h.send(c, contract.ChatMessage{Type: "error", Text: "Unknown chat message type."})
	}
}

// Called under the hub lock. One writer owns each WebSocket connection.
// Non-blocking send kicks slow readers instead of stalling the whole chat hub.
func (h *Hub) send(c *client, msg contract.ChatMessage) {
	select {
	case c.out <- msg:
	default:
		h.removeLocked(c)
	}
}

// write drains c.out sequentially (gorilla/websocket forbids concurrent writes on one conn).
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

// removeLocked runs under h.mu so delete(rooms) + close(out) can never race with send().
func (h *Hub) removeLocked(c *client) {
	if _, present := h.rooms[c]; present {
		delete(h.rooms, c)
		close(c.out)
		c.conn.Close()
	}
}
