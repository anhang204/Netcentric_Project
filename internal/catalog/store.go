// [LUỒNG DEMO 2 & 4 - LƯU TRỮ SQLITE CỦA CATALOG]
// Chỉ thuộc quyền sở hữu của tiến trình cmd/catalog. Quản lý file catalog.db:
//   - Seed đúng 1 lần 30 bộ manga (15 thể loại) khi DB mới khởi tạo
//   - Tìm kiếm theo tên (Discover) và lấy chi tiết theo ID (Discover + kiểm tra trần chapter của Library)
//   - Tăng tổng số chapter nguyên tử (Admin release)
package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

type Manga struct {
	ID            string
	Title         string
	Author        string
	Genres        []string
	Status        string
	TotalChapters int
	Description   string
}

type Store struct{ db *sql.DB }

var ErrNotFound = errors.New("manga not found")
var ErrInvalid = errors.New("invalid manga request")

func Open(path string) (*Store, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return nil, err
	}
	// Mở SQLite với busy_timeout=5000ms và giới hạn đúng 1 connection để tuần tự hóa thao tác ghi (tránh SQLITE_BUSY).
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(absPath)}
	if !strings.HasPrefix(uri.Path, "/") {
		uri.Path = "/" + uri.Path
	}
	uri.RawQuery = "_busy_timeout=5000"
	db, err := sql.Open("sqlite3", uri.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	const schema = `CREATE TABLE IF NOT EXISTS manga (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		author TEXT NOT NULL,
		genres TEXT NOT NULL,
		status TEXT NOT NULL,
		total_chapters INTEGER NOT NULL CHECK (total_chapters >= 0),
		description TEXT NOT NULL
	)`
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize catalog database: %w", err)
	}
	// Seed có tính lũy đẳng (idempotent): chỉ chèn 30 truyện mẫu khi bảng đang rỗng (count == 0).
	// Khi khởi động lại với cùng CATALOG_DB_PATH sẽ giữ nguyên tổng chapter đã phát hành và không bị nhân đôi dữ liệu.
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM manga").Scan(&count); err != nil {
		db.Close()
		return nil, err
	}
	if count == 0 {
		if err := seed(context.Background(), db); err != nil {
			db.Close()
			return nil, fmt.Errorf("seed catalog: %w", err)
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// seed chèn cả 30 đầu truyện trong 1 SQL transaction duy nhất để tránh DB bị seed dở dang nếu lỗi giữa chừng.
func seed(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, item := range starterManga {
		genres, _ := json.Marshal(item.Genres)
		if _, err := tx.ExecContext(ctx, `INSERT INTO manga
			(id,title,author,genres,status,total_chapters,description) VALUES(?,?,?,?,?,?,?)`,
			item.ID, item.Title, item.Author, string(genres), item.Status, item.TotalChapters, item.Description); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Search tìm kiếm bằng truy vấn tham số hóa (chống SQL Injection), không phân biệt hoa thường theo title.
// Nếu query rỗng sẽ trả về toàn bộ danh sách truyện sắp xếp theo bảng chữ cái.
func (s *Store) Search(ctx context.Context, query string) ([]Manga, error) {
	query = strings.TrimSpace(strings.ToLower(query))
	rows, err := s.db.QueryContext(ctx, `SELECT id,title,author,genres,status,total_chapters,description
		FROM manga WHERE ? = '' OR lower(title) LIKE ? ORDER BY title`, query, "%"+query+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Manga, 0)
	for rows.Next() {
		item, err := scanManga(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// Get tra cứu 1 bộ manga theo ID; ánh xạ sql.ErrNoRows sang ErrNotFound (gRPC NotFound -> HTTP 404).
func (s *Store) Get(ctx context.Context, id string) (Manga, error) {
	if strings.TrimSpace(id) == "" {
		return Manga{}, ErrInvalid
	}
	item, err := scanManga(s.db.QueryRowContext(ctx, `SELECT id,title,author,genres,status,total_chapters,description
		FROM manga WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Manga{}, ErrNotFound
	}
	return item, err
}

// UpdateChapters cập nhật tăng total_chapters một cách NGUYÊN TỬ (chỉ ghi khi số mới lớn hơn số cũ).
// Lý do dùng điều kiện WHERE total_chapters < ?: ngăn 2 lệnh release đồng thời ghi đè giảm chapter (tránh race condition).
func (s *Store) UpdateChapters(ctx context.Context, id string, total int) (Manga, error) {
	if strings.TrimSpace(id) == "" || total < 0 {
		return Manga{}, ErrInvalid
	}
	result, err := s.db.ExecContext(ctx, `UPDATE manga SET total_chapters = ? WHERE id = ? AND total_chapters < ?`, total, id, total)
	if err != nil {
		return Manga{}, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return Manga{}, err
	}
	// Nếu không có dòng nào đổi, gọi Get() để phân biệt truyện không tồn tại (ErrNotFound) vs tổng chapter không tăng (ErrInvalid).
	if changed == 0 {
		item, err := s.Get(ctx, id)
		if err != nil {
			return Manga{}, err
		}
		return Manga{}, fmt.Errorf("chapter total must be greater than the current total (%d): %w", item.TotalChapters, ErrInvalid)
	}
	return s.Get(ctx, id)
}

type rowScanner interface{ Scan(...any) error }

func scanManga(row rowScanner) (Manga, error) {
	var item Manga
	var rawGenres string
	err := row.Scan(&item.ID, &item.Title, &item.Author, &rawGenres, &item.Status, &item.TotalChapters, &item.Description)
	if err != nil {
		return Manga{}, err
	}
	if err := json.Unmarshal([]byte(rawGenres), &item.Genres); err != nil {
		return Manga{}, err
	}
	return item, nil
}
