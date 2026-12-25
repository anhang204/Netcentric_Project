// [LUỒNG DEMO 0 - LƯU TRỮ SQLITE NGƯỜI DÙNG CỦA BACKEND]
// Chỉ thuộc quyền sở hữu của cmd/backend. Mở file users.db và chạy schema.sql được nhúng sẵn
// (bảng users + user_library). Tách biệt hoàn toàn với catalog.db của tiến trình Catalog.
package store

import (
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed schema.sql
var schema string

func Open(path string) (*sql.DB, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
	if !strings.HasPrefix(uri.Path, "/") {
		uri.Path = "/" + uri.Path
	}
	// Bật kiểm tra khóa ngoại SQLite (mặc định bị TẮT trong SQLite) và đặt busy_timeout 5 giây.
	uri.RawQuery = "_foreign_keys=on&_busy_timeout=5000"
	db, err := sql.Open("sqlite3", uri.String())
	if err != nil {
		return nil, err
	}
	// Giới hạn 1 connection để tuần tự hóa toàn bộ lệnh ghi vào SQLite, triệt tiêu lỗi SQLITE_BUSY khi ghi đồng thời.
	db.SetMaxOpenConns(1)
	// Khởi tạo bảng users và user_library an toàn (CREATE TABLE IF NOT EXISTS).
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize users database: %w", err)
	}
	return db, nil
}
