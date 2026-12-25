// [LUỒNG DEMO 4 - MÁY CHỦ THÔNG BÁO CHAPTER MỚI QUA UDP (:9091)]
// Cơ chế pub/sub phi kết nối trạng thái mềm (soft-state) trên UDP:
//   - Client gửi gói JSON subscribe/unsubscribe có JWT từ chính socket đang lắng nghe alert.
//   - Server lưu địa chỉ nguồn thực tế (remote.String()) với hạn lease 90s (không vượt quá JWT exp); client gia hạn mỗi 30s.
//   - Khi có release từ Catalog, Publish gửi mỗi subscriber còn hạn 1 datagram JSON best-effort.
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

// Start mở cổng UDP_ADDR và bắt đầu nhận các gói đăng ký có xác thực JWT.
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

// serve chạy ở goroutine nền để xử lý các gói subscribe và unsubscribe.
func (s *Server) serve() {
	buffer := make([]byte, 2048)
	for {
		// Bước 1: Đọc trọn 1 UDP datagram kèm địa chỉ nguồn IP:port thực tế của máy gửi.
		n, remote, err := s.conn.ReadFromUDP(buffer)
		if err != nil {
			return
		}
		// Bước 2: Bỏ qua im lặng (silent drop) gói sai định dạng hoặc JWT lỗi/hết hạn (chống UDP Amplification DDoS).
		var message Message
		if json.Unmarshal(buffer[:n], &message) != nil || message.Type != "subscribe" && message.Type != "unsubscribe" {
			continue
		}
		identity, err := s.verify(message.Token)
		if err != nil || !identity.ExpiresAt.After(time.Now()) {
			continue
		}
		// Bước 3: Chỉ cho phép unsubscribe khi khớp đủ cả địa chỉ nguồn, userID và sessionID (chống hủy hộ).
		key := remote.String()
		if message.Type == "unsubscribe" {
			s.mu.Lock()
			if current, ok := s.subs[key]; ok && current.userID == identity.UserID && current.sessionID == identity.SessionID {
				delete(s.subs, key)
			}
			s.mu.Unlock()
			continue
		}
		// Bước 4: Lưu/gia hạn đăng ký với TTL = min(hiện tại + 90s, hạn JWT) và gửi trả gói ACK "subscribed".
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

// Publish gửi thông báo ra chapter mới dạng best-effort tới toàn bộ subscriber còn hạn.
// Được releases.Handler.Release gọi chỉ sau khi catalog.db đã commit xong số chapter mới.
func (s *Server) Publish(manga contract.Manga) {
	data, err := json.Marshal(Message{Type: "new_chapter", MangaID: manga.ID, Chapter: manga.TotalChapters})
	if err != nil {
		return
	}
	now := time.Now()
	// Copy danh sách địa chỉ còn hạn ra slice và dọn dần (lazy-evict) các entry hết TTL dưới mutex.
	// Nhả mutex TRƯỚC KHI gọi WriteToUDP để I/O mạng không chặn các luồng đăng ký mới.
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
	// Phát best-effort: nếu một client đã đóng đột ngột cũng không gây lỗi hay ảnh hưởng các máy khác.
	for _, address := range addresses {
		_, _ = s.conn.WriteToUDP(data, address)
	}
}
