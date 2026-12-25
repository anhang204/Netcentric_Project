-- [DEMO FLOW 0 & 1 - BACKEND USER SQLITE SCHEMA (users.db)]
-- Owned exclusively by cmd/backend (separate from cmd/catalog's catalog.db).

-- Registered reader accounts; password_hash always stores a salted bcrypt digest.
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TEXT NOT NULL
);

-- Per-account reading progress.
-- Composite PRIMARY KEY (user_id, manga_id) prevents duplicate library rows per account.
-- Note: manga_id has no SQL FOREIGN KEY because manga rows live in a separate process/DB (catalog.db);
-- referential integrity is enforced via gRPC GetManga in internal/backend/library/http.go.
CREATE TABLE IF NOT EXISTS user_library (
    user_id INTEGER NOT NULL REFERENCES users(id),
    manga_id TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('plan-to-read', 'reading', 'completed')),
    current_chapter INTEGER NOT NULL CHECK (current_chapter >= 0),
    updated_at TEXT NOT NULL,
    version INTEGER NOT NULL CHECK (version > 0),
    PRIMARY KEY (user_id, manga_id)
);
