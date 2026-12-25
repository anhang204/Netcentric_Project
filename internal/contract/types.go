// [HỢP ĐỒNG CHUNG - KIỂU DỮ LIỆU TRUYỀN MẠNG & LỖI MIỀN]
// Các struct JSON và biến lỗi dùng chung giữa TUI client và các handler ở Backend.
package contract

import (
	"errors"
	"time"
)

// Identity luôn được rút trích từ JWT đã xác thực, tuyệt đối không tin dữ liệu client gửi trong body.
// UserID dùng để tách biệt dữ liệu từng tài khoản trong DB; SessionID phân biệt 2 máy đăng nhập cùng 1 tài khoản.
type Identity struct {
	UserID    int64
	Username  string
	SessionID string
	ExpiresAt time.Time
}

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Manga struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Author        string   `json:"author"`
	Genres        []string `json:"genres"`
	Status        string   `json:"status"`
	TotalChapters int      `json:"total_chapters"`
	Description   string   `json:"description"`
}

// Lớp catalogclient ánh xạ mã lỗi gRPC sang các lỗi chuẩn này cho tầng HTTP.
// Nhờ vậy package HTTP/Library hoàn toàn tách rời khỏi thư viện google.golang.org/grpc và dễ unit test bằng fake.
var (
	ErrInvalidCatalogInput = errors.New("invalid catalog input")
	ErrMangaNotFound       = errors.New("manga not found")
	ErrCatalogUnavailable  = errors.New("catalog unavailable")
)

// LibraryEntry đại diện cho một dòng trong bảng users.db/user_library.
// Version tự tăng sau mỗi lần commit để TUI loại bỏ các gói tin/phản hồi cũ đến trễ (out-of-order).
type LibraryEntry struct {
	MangaID        string `json:"manga_id"`
	Status         string `json:"status"`
	CurrentChapter int    `json:"current_chapter"`
	UpdatedAt      string `json:"updated_at"`
	Version        int64  `json:"version"`
}

type LibraryList struct {
	Items []LibraryEntry `json:"items"`
}

type AddMangaRequest struct {
	MangaID string `json:"manga_id"`
}

// Dùng con trỏ (*int, *string) kết hợp omitempty để hỗ trợ cập nhật từng phần (partial update):
// trường nào không sửa sẽ để nil, giúp COALESCE trong SQLite giữ nguyên sửa đổi đồng thời của máy khác.
type UpdateProgressRequest struct {
	CurrentChapter *int    `json:"current_chapter,omitempty"`
	Status         *string `json:"status,omitempty"`
}

const (
	PlanToRead = "plan-to-read"
	Reading    = "reading"
	Completed  = "completed"
)

// TCPAuth là gói JSON kết thúc bằng '\n' dùng để bắt tay xác thực trên TCP :9090 (auth -> auth_ok / auth_rejected).
type TCPAuth struct {
	Type  string `json:"type"`
	Token string `json:"token,omitempty"`
}

// ProgressEvent là 1 dòng JSON kết thúc bằng '\n' đẩy qua TCP :9090 tới các phiên cùng tài khoản sau khi commit DB.
type ProgressEvent struct {
	Type      string `json:"type"`
	MangaID   string `json:"manga_id"`
	Chapter   int    `json:"chapter"`
	Status    string `json:"status"`
	UpdatedAt string `json:"updated_at"`
	Version   int64  `json:"version"`
}

// ChatMessage là khung JSON trao đổi hai chiều qua WebSocket /ws (join, joined, chat, error).
type ChatMessage struct {
	Type   string `json:"type"`
	Room   string `json:"room,omitempty"`
	Text   string `json:"text,omitempty"`
	Sender string `json:"sender,omitempty"`
}
