// [LUỒNG DEMO 3 - HUB ĐỒNG BỘ TIẾN ĐỘ QUA RAW TCP (:9090)]
// Giữ các kết nối TCP dài hạn đã xác thực trong RAM (in-memory).
// Tách khung (Framing): mỗi JSON kết thúc bằng ký tự xuống dòng '\n', dùng ReadSlice('\n') để ghép gói bị tách
// và từ chối gói đứt giữa chừng (EOF thiếu '\n').
// Định tuyến: chỉ đẩy progress_updated cho phiên KHÁC của CÙNG tài khoản (cùng UserID, khác SessionID).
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

// Serve chấp nhận kết nối TCP trên cổng TCP_ADDR (:9090) và tạo 1 goroutine đọc riêng cho mỗi client.
func (h *Hub) Serve(listener net.Listener) error {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		// Channel có bộ đệm 16 phần tử giúp tách biệt client mạng chậm, không làm treo lệnh HTTP Save.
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

// read thực hiện bắt tay auth 1 lần lúc mới kết nối, sau đó block chờ client ngắt kết nối hoặc hết hạn JWT.
func (h *Hub) read(client *session) {
	defer h.remove(client)
	// Bước 1: Bắt buộc client gửi khung auth đầu tiên trong vòng 5 giây (tối đa 8192 bytes).
	// Lý do dùng ReadSlice('\n') thay cho bufio.Scanner: Scanner chấp nhận nhầm dữ liệu thiếu '\n' khi gặp EOF.
	client.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	frames := bufio.NewReaderSize(client.conn, 8192)
	line, err := frames.ReadSlice('\n')
	var auth contract.TCPAuth
	if err != nil || json.Unmarshal(line, &auth) != nil || auth.Type != "auth" {
		return
	}
	// Bước 2: Xác thực JWT; nếu sai hoặc hết hạn thì trả auth_rejected rồi đóng kết nối.
	user, err := h.verify(auth.Token)
	if err != nil {
		client.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		json.NewEncoder(client.conn).Encode(contract.TCPAuth{Type: "auth_rejected"})
		return
	}
	// Bước 3: Gắn read deadline bằng đúng mốc hết hạn JWT để server tự động đóng socket khi token hết hạn.
	client.conn.SetReadDeadline(user.ExpiresAt)
	h.mu.Lock()
	client.user = user
	h.mu.Unlock()
	// Bước 4: Khởi chạy đúng 1 goroutine ghi chuyên biệt (gửi auth_ok rồi tuần tự đẩy các progress_updated).
	go h.write(client)
	// Bước 5: Sau auth, luồng này chỉ đẩy 1 chiều từ server xuống client. ReadByte() block để vừa phát hiện
	// client ngắt kết nối (EOF), vừa chặn byte rác vi phạm giao thức, vừa tự thoát đúng lúc hết hạn JWT.
	frames.ReadByte()
}

// write là goroutine duy nhất được phép ghi lên TCP socket này (tránh đụng độ ghi đồng thời).
func (h *Hub) write(client *session) {
	defer h.remove(client)
	encoder := json.NewEncoder(client.conn) // Hàm Encode tự động gắn '\n' vào cuối mỗi khung JSON.
	client.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if err := encoder.Encode(contract.TCPAuth{Type: "auth_ok"}); err != nil {
		return
	}
	for event := range client.events {
		// Write deadline 2s tránh trường hợp client treo mạng làm kẹt mãi goroutine ghi.
		client.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		if err := encoder.Encode(event); err != nil {
			return
		}
	}
}

// Publish được library.Handler.Update gọi NGAY SAU KHI SQLite commit thành công version mới.
// Đẩy sự kiện không chặn (non-blocking) tới các phiên còn hạn khác của cùng tài khoản.
func (h *Hub) Publish(origin contract.Identity, entry contract.LibraryEntry) {
	event := contract.ProgressEvent{
		Type: "progress_updated", MangaID: entry.MangaID, Chapter: entry.CurrentChapter,
		Status: entry.Status, UpdatedAt: entry.UpdatedAt, Version: entry.Version,
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	for client := range h.sessions {
		// Bất biến định tuyến: cùng UserID (cách ly tài khoản), khác SessionID (không dội lại máy gửi), JWT còn hạn.
		if client.user.UserID != origin.UserID || client.user.SessionID == origin.SessionID || !client.user.ExpiresAt.After(now) {
			continue
		}
		select {
		case client.events <- event:
		default:
			// Client quá chậm làm đầy buffer 16 -> đóng kết nối để tự reconnect & reload HTTP, không làm chậm máy khác.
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

// removeLocked bắt buộc chạy dưới khóa h.mu để delete + close(events) không bao giờ panic send-on-closed-channel.
func (h *Hub) removeLocked(client *session) {
	if _, ok := h.sessions[client]; ok {
		delete(h.sessions, client)
		close(client.events)
		client.conn.Close()
	}
}
