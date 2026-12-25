-- [LUỒNG DEMO 0 & 1 - SCHEMA SQLITE NGƯỜI DÙNG (users.db)]
-- Thuộc quyền sở hữu riêng của cmd/backend (tách biệt với catalog.db của cmd/catalog).

-- Bảng tài khoản người đọc; password_hash luôn lưu chuỗi băm bcrypt có salt, không bao giờ lưu mật khẩu thô.
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TEXT NOT NULL
);

-- Bảng tiến độ đọc riêng của từng tài khoản.
-- Khóa chính tổ hợp PRIMARY KEY (user_id, manga_id) ngăn 1 tài khoản thêm trùng 1 bộ truyện.
-- Lưu ý khi hỏi đáp: manga_id KHÔNG có SQL FOREIGN KEY vì bảng manga nằm ở tiến trình/DB khác (catalog.db);
-- tính toàn vẹn tham chiếu được đảm bảo ở tầng ứng dụng qua gRPC GetManga trong internal/backend/library/http.go.
CREATE TABLE IF NOT EXISTS user_library (
    user_id INTEGER NOT NULL REFERENCES users(id),
    manga_id TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('plan-to-read', 'reading', 'completed')),
    current_chapter INTEGER NOT NULL CHECK (current_chapter >= 0),
    updated_at TEXT NOT NULL,
    version INTEGER NOT NULL CHECK (version > 0),
    PRIMARY KEY (user_id, manga_id)
);
