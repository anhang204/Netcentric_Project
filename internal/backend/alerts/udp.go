// [DEMO FLOW 4 - UDP CHAPTER RELEASE ALERT SERVER (:9091)]
// Connectionless soft-state pub/sub over UDP:
//   - Clients send authenticated subscribe/unsubscribe JSON datagrams from their listening socket.
//   - Server keys subscriptions by actual packet source address (remote.String()) with a 90s lease
//     (capped at JWT expiry). Clients renew every 30s.
//   - On catalog release, Publish broadcasts one best-effort JSON datagram per active subscriber.
package alerts

import (
	"encoding/json"
	"net"
	"sync"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/contract"
)

const subscriptionTTL = 90 * time.Second

type Message struct {
	Type      string `json:"type"`
	Token     string `json:"token,omitempty"`
	MangaID   string `json:"manga_id,omitempty"`
	Chapter   int    `json:"chapter,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

type subscriber struct {
	address   *net.UDPAddr
	userID    int64
	sessionID string
	expiresAt time.Time
}

type Server struct {
	conn   *net.UDPConn
	verify func(string) (contract.Identity, error)
	mu     sync.Mutex
	subs   map[string]subscriber
	once   sync.Once
}

// Start binds UDP_ADDR and begins accepting authenticated subscriptions.
func Start(address string, verify func(string) (contract.Identity, error)) (*Server, error) {
	local, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp", local)
	if err != nil {
		return nil, err
	}
	s := &Server{conn: conn, verify: verify, subs: make(map[string]subscriber)}
	go s.serve()
	return s, nil
}

func (s *Server) Addr() net.Addr { return s.conn.LocalAddr() }

func (s *Server) Close() error {
	var err error
	s.once.Do(func() { err = s.conn.Close() })
	return err
}

// serve runs in a background goroutine processing subscribe and unsubscribe datagrams.
func (s *Server) serve() {
	buffer := make([]byte, 2048)
	for {
		// Step 1: Read one complete UDP datagram along with the sender's actual source IP:port.
		n, remote, err := s.conn.ReadFromUDP(buffer)
		if err != nil {
			return
		}
		// Step 2: Silently drop malformed packets or invalid/expired JWTs (prevents UDP amplification attacks).
		var message Message
		if json.Unmarshal(buffer[:n], &message) != nil || message.Type != "subscribe" && message.Type != "unsubscribe" {
			continue
		}
		identity, err := s.verify(message.Token)
		if err != nil || !identity.ExpiresAt.After(time.Now()) {
			continue
		}
		// Step 3: Handle unsubscribe only when source address, userID, and sessionID all match.
		key := remote.String()
		if message.Type == "unsubscribe" {
			s.mu.Lock()
			if current, ok := s.subs[key]; ok && current.userID == identity.UserID && current.sessionID == identity.SessionID {
				delete(s.subs, key)
			}
			s.mu.Unlock()
			continue
		}
		// Step 4: Upsert subscription with TTL = min(now + 90s, JWT ExpiresAt) and reply with ACK.
		expires := time.Now().Add(subscriptionTTL)
		if identity.ExpiresAt.Before(expires) {
			expires = identity.ExpiresAt
		}
		s.mu.Lock()
		s.subs[key] = subscriber{address: remote, userID: identity.UserID, sessionID: identity.SessionID, expiresAt: expires}
		s.mu.Unlock()
		ack, _ := json.Marshal(Message{Type: "subscribed", ExpiresAt: expires.UTC().Format(time.RFC3339)})
		_, _ = s.conn.WriteToUDP(ack, remote)
	}
}

// Publish sends best-effort chapter alerts to current subscriptions.
// Called by releases.Handler.Release only after catalog.db has committed the new chapter total.
func (s *Server) Publish(manga contract.Manga) {
	data, err := json.Marshal(Message{Type: "new_chapter", MangaID: manga.ID, Chapter: manga.TotalChapters})
	if err != nil {
		return
	}
	now := time.Now()
	// Snapshot active addresses under the lock and lazily evict expired entries.
	// Unlock BEFORE WriteToUDP so network I/O never blocks incoming subscriptions.
	s.mu.Lock()
	addresses := make([]*net.UDPAddr, 0, len(s.subs))
	for key, sub := range s.subs {
		if !sub.expiresAt.After(now) {
			delete(s.subs, key)
			continue
		}
		addresses = append(addresses, sub.address)
	}
	s.mu.Unlock()
	// Best-effort fan-out: a closed or unreachable receiver does not affect other subscribers.
	for _, address := range addresses {
		_, _ = s.conn.WriteToUDP(data, address)
	}
}
