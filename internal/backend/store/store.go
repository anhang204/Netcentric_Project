// [DEMO FLOW 0 - BACKEND USER SQLITE STORAGE]
// Owned exclusively by cmd/backend. Opens users.db and applies embedded schema.sql
// (users + user_library tables). Keeps backend data strictly separated from catalog.db.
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
	// Enable SQLite foreign keys (OFF by default in SQLite) and 5s busy timeout.
	uri.RawQuery = "_foreign_keys=on&_busy_timeout=5000"
	db, err := sql.Open("sqlite3", uri.String())
	if err != nil {
		return nil, err
	}
	// One connection is enough for the local demo and serializes SQLite writes (prevents SQLITE_BUSY).
	db.SetMaxOpenConns(1)
	// Idempotently initialize users and user_library tables (CREATE TABLE IF NOT EXISTS).
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize users database: %w", err)
	}
	return db, nil
}
