// [LUỒNG DEMO 2 & 3 - TRUY VẤN SQLITE CỦA THƯ VIỆN]
// Lưu trữ danh sách truyện của từng người dùng trong users.db với khóa chính tổ hợp (user_id, manga_id)
// và bộ đếm version tăng đơn điệu để sắp xếp thứ tự khi nhiều thiết bị cùng chỉnh sửa.
package library

import (
	"context"
	"errors"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/contract"
)

var errDuplicate = errors.New("manga is already in the library")

const entryColumns = "manga_id, status, current_chapter, updated_at, version"

// list lấy toàn bộ truyện thuộc riêng userID, sắp xếp cố định theo manga_id.
func (h Handler) list(ctx context.Context, userID int64) ([]contract.LibraryEntry, error) {
	rows, err := h.DB.QueryContext(ctx, "SELECT "+entryColumns+" FROM user_library WHERE user_id = ? ORDER BY manga_id", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := make([]contract.LibraryEntry, 0)
	for rows.Next() {
		var entry contract.LibraryEntry
		if err := rows.Scan(&entry.MangaID, &entry.Status, &entry.CurrentChapter, &entry.UpdatedAt, &entry.Version); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

// add chèn nguyên tử dòng mới (version=1, plan-to-read, chapter=0).
// Dùng ON CONFLICT DO NOTHING + RowsAffected()==0 phát hiện trùng lặp không dính race condition TOCTOU.
func (h Handler) add(ctx context.Context, userID int64, mangaID string) (contract.LibraryEntry, error) {
	entry := contract.LibraryEntry{
		MangaID: mangaID, Status: contract.PlanToRead, Version: 1, UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano),
	}
	result, err := h.DB.ExecContext(ctx, `
		INSERT INTO user_library (user_id, manga_id, status, current_chapter, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT(user_id, manga_id) DO NOTHING`,
		userID, entry.MangaID, entry.Status, entry.CurrentChapter, entry.UpdatedAt, entry.Version)
	if err != nil {
		return entry, err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return entry, errDuplicate
	}
	return entry, err
}

// update chạy 1 SQLite transaction nguyên tử: dùng COALESCE chỉ ghi đè trường khác nil
// (bảo toàn thay đổi đồng thời ở trường còn lại từ máy khác) và tự tăng version = version + 1.
func (h Handler) update(ctx context.Context, userID int64, mangaID string, input contract.UpdateProgressRequest) (contract.LibraryEntry, error) {
	var entry contract.LibraryEntry
	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		return entry, err
	}
	defer tx.Rollback()
	// Bất biến quan trọng: UPDATE và version mới PHẢI được commit xong trước khi phát sự kiện TCP.
	row := tx.QueryRowContext(ctx, `
		UPDATE user_library
		SET current_chapter = COALESCE(?, current_chapter), status = COALESCE(?, status),
		    updated_at = ?, version = version + 1
		WHERE user_id = ? AND manga_id = ?
		RETURNING `+entryColumns,
		input.CurrentChapter, input.Status, time.Now().UTC().Format(time.RFC3339Nano), userID, mangaID)
	if err := row.Scan(&entry.MangaID, &entry.Status, &entry.CurrentChapter, &entry.UpdatedAt, &entry.Version); err != nil {
		return entry, err
	}
	return entry, tx.Commit()
}
