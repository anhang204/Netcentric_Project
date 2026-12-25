// [DEMO FLOW 3 - RAW TCP PROGRESS SYNC HUB (:9090)]
// Maintains authenticated long-lived TCP connections in memory.
// Framing: newline-delimited JSON (\n) using ReadSlice('\n') so split writes reassemble and
// incomplete EOF fragments without '\n' are rejected.
// Routing: pushes progress_updated ONLY to sibling sessions (same UserID, different SessionID).
package progress

import (
	"bufio"
	"encoding/json"
	"net"
	"sync"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/contract"
)

type session struct {
	conn   net.Conn
	user   contract.Identity
	events chan contract.ProgressEvent
}

type Hub struct {
	mu       sync.Mutex
	sessions map[*session]struct{}
	closed   bool
	verify   func(string) (contract.Identity, error)
}

func New(verify func(string) (contract.Identity, error)) *Hub {
	return &Hub{sessions: make(map[*session]struct{}), verify: verify}
}

// Serve accepts TCP connections on TCP_ADDR (:9090) and spawns one reader goroutine per client.
func (h *Hub) Serve(listener net.Listener) error {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		// Bounded channel (size 16) isolates slow consumers from blocking HTTP progress saves.
		client := &session{conn: conn, events: make(chan contract.ProgressEvent, 16)}
		h.mu.Lock()
		if h.closed {
			h.mu.Unlock()
			conn.Close()
			return net.ErrClosed
		}
		h.sessions[client] = struct{}{}
		h.mu.Unlock()
		go h.read(client)
	}
}

// read handles the one-time TCP auth handshake, then blocks until disconnect or JWT expiration.
func (h *Hub) read(client *session) {
	defer h.remove(client)
	// Step 1: Require the initial auth frame within 5 seconds (max 8192 bytes).
	// ReadSlice('\n') is used instead of bufio.Scanner because Scanner accepts EOF without '\n'.
	client.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	frames := bufio.NewReaderSize(client.conn, 8192)
	line, err := frames.ReadSlice('\n')
	var auth contract.TCPAuth
	if err != nil || json.Unmarshal(line, &auth) != nil || auth.Type != "auth" {
		return
	}
	// Step 2: Verify JWT; reject invalid/expired tokens with auth_rejected before closing.
	user, err := h.verify(auth.Token)
	if err != nil {
		client.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		json.NewEncoder(client.conn).Encode(contract.TCPAuth{Type: "auth_rejected"})
		return
	}
	// Step 3: Pin read deadline to JWT ExpiresAt so expired sessions are closed automatically.
	client.conn.SetReadDeadline(user.ExpiresAt)
	h.mu.Lock()
	client.user = user
	h.mu.Unlock()
	// Step 4: Start the single dedicated writer goroutine (sends auth_ok, then pushed events).
	go h.write(client)
	// Step 5: After authentication the client only receives updates. Reading detects disconnects,
	// protocol violations, and JWT expiry via the read deadline set above.
	frames.ReadByte()
}

// write is the sole writer for this TCP socket, serializing auth_ok and progress_updated frames.
func (h *Hub) write(client *session) {
	defer h.remove(client)
	encoder := json.NewEncoder(client.conn) // Encode appends a newline to each frame.
	client.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if err := encoder.Encode(contract.TCPAuth{Type: "auth_ok"}); err != nil {
		return
	}
	for event := range client.events {
		// 2s write deadline prevents a stalled peer from hanging this writer goroutine forever.
		client.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		if err := encoder.Encode(event); err != nil {
			return
		}
	}
}

// Publish is called by library.Handler.Update right AFTER SQLite commits a new version.
// Enqueues non-blockingly to other non-expired sessions of the same account.
func (h *Hub) Publish(origin contract.Identity, entry contract.LibraryEntry) {
	event := contract.ProgressEvent{
		Type: "progress_updated", MangaID: entry.MangaID, Chapter: entry.CurrentChapter,
		Status: entry.Status, UpdatedAt: entry.UpdatedAt, Version: entry.Version,
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	for client := range h.sessions {
		// Routing invariant: same UserID (account isolation), different SessionID (no echo to sender), unexpired JWT.
		if client.user.UserID != origin.UserID || client.user.SessionID == origin.SessionID || !client.user.ExpiresAt.After(now) {
			continue
		}
		select {
		case client.events <- event:
		default:
			// A stalled connection may reconnect and reload via HTTP. It must not block other sessions.
			h.removeLocked(client)
		}
	}
}

func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for client := range h.sessions {
		h.removeLocked(client)
	}
}

func (h *Hub) remove(client *session) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.removeLocked(client)
}

// removeLocked must be called while holding h.mu so delete + close(events) cannot race with Publish.
func (h *Hub) removeLocked(client *session) {
	if _, ok := h.sessions[client]; ok {
		delete(h.sessions, client)
		close(client.events)
		client.conn.Close()
	}
}
