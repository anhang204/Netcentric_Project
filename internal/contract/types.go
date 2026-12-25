// [SHARED CONTRACT - WIRE TYPES & DOMAIN ERRORS]
// Shared JSON structs and sentinel errors used across TUI clients and Backend handlers.
package contract

import (
	"errors"
	"time"
)

// Identity comes from a verified login token, never from a request body.
// UserID isolates database rows per account; SessionID distinguishes sibling logins of the same account.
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

// The catalog client maps RPC failures to these errors for the HTTP layer.
// This decouples HTTP/Library packages from google.golang.org/grpc status codes.
var (
	ErrInvalidCatalogInput = errors.New("invalid catalog input")
	ErrMangaNotFound       = errors.New("manga not found")
	ErrCatalogUnavailable  = errors.New("catalog unavailable")
)

// LibraryEntry represents one persisted row in users.db/user_library.
// Version increments atomically on every commit so TUIs reject out-of-order updates.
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

// Pointer fields + omitempty enable partial updates: omitted fields stay nil so
// SQLite COALESCE preserves concurrent edits made to the other field by another session.
type UpdateProgressRequest struct {
	CurrentChapter *int    `json:"current_chapter,omitempty"`
	Status         *string `json:"status,omitempty"`
}

const (
	PlanToRead = "plan-to-read"
	Reading    = "reading"
	Completed  = "completed"
)

// TCPAuth is the newline-delimited auth handshake frame on TCP :9090 (auth -> auth_ok / auth_rejected).
type TCPAuth struct {
	Type  string `json:"type"`
	Token string `json:"token,omitempty"`
}

// ProgressEvent is pushed as a single JSON line (\n) over TCP :9090 to sibling sessions after DB commit.
type ProgressEvent struct {
	Type      string `json:"type"`
	MangaID   string `json:"manga_id"`
	Chapter   int    `json:"chapter"`
	Status    string `json:"status"`
	UpdatedAt string `json:"updated_at"`
	Version   int64  `json:"version"`
}

// ChatMessage is exchanged as WebSocket JSON frames on /ws (join, joined, chat, error).
type ChatMessage struct {
	Type   string `json:"type"`
	Room   string `json:"room,omitempty"`
	Text   string `json:"text,omitempty"`
	Sender string `json:"sender,omitempty"`
}
