// [LUỒNG DEMO 2, 3 & 6 - HANDLER HTTP THƯ VIỆN CÁ NHÂN]
// Phục vụ GET /api/library, POST /api/library và PUT /api/library/:mangaId/progress.
// Mọi thao tác đọc/ghi đều lọc theo UserID đã xác thực từ JWT (tuyệt đối không tin user_id từ body).
// Chỉ gọi gRPC Catalog khi cần kiểm tra truyện mới hoặc trần chapter; việc đọc thư viện và sửa
// trạng thái (status-only) vẫn chạy trực tiếp trên users.db ngay cả khi Catalog bị tắt.
package library

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/anhang204/Netcentric_Project/internal/backend/accounts"
	"github.com/anhang204/Netcentric_Project/internal/backend/httpjson"
	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gin-gonic/gin"
)

// Catalog là phần interface tối giản của gRPC adapter mà package library cần dùng (dễ mock khi unit test).
type Catalog interface {
	GetManga(ctx context.Context, id string) (contract.Manga, error)
}

type Handler struct {
	DB      *sql.DB
	Catalog Catalog
	Publish func(contract.Identity, contract.LibraryEntry)
}

// List chỉ đọc từ users.db nên My Library vẫn hoạt động bình thường khi cmd/catalog bị tắt.
func (h Handler) List(c *gin.Context) {
	entries, err := h.list(c.Request.Context(), accounts.User(c).UserID)
	if err != nil {
		libraryError(c, err)
		return
	}
	c.JSON(http.StatusOK, contract.LibraryList{Items: entries})
}

// Add xác nhận manga tồn tại trong Catalog qua gRPC GetManga (toàn vẹn tham chiếu ở tầng ứng dụng)
// trước khi chèn dòng khởi đầu (chapter 0, plan-to-read, version 1) vào users.db.
func (h Handler) Add(c *gin.Context) {
	var input contract.AddMangaRequest
	if err := httpjson.Read(c, &input); err != nil {
		httpjson.Error(c, http.StatusBadRequest, "invalid_input", "Enter a manga ID.")
		return
	}
	input.MangaID = strings.TrimSpace(input.MangaID)
	// Bước 1: Xác nhận manga_id có thật trong dịch vụ Catalog riêng biệt.
	if _, ok := h.findManga(c, input.MangaID); !ok {
		return
	}
	// Bước 2: Chèn vào user_library (nếu đã có sẵn -> trả HTTP 409).
	entry, err := h.add(c.Request.Context(), accounts.User(c).UserID, input.MangaID)
	if errors.Is(err, errDuplicate) {
		httpjson.Error(c, http.StatusConflict, "duplicate_entry", "This manga is already in your library.")
		return
	}
	if err != nil {
		libraryError(c, err)
		return
	}
	c.JSON(http.StatusCreated, entry)
}

// Update xử lý cập nhật tiến độ từng phần (chapter và/hoặc status).
// Luồng: kiểm tra input -> gọi gRPC kiểm tra trần chapter (chỉ khi sửa chapter) ->
// commit SQLite nguyên tử (COALESCE + version+1) -> đẩy TCP progress_updated -> trả HTTP 200.
func (h Handler) Update(c *gin.Context) {
	id := strings.TrimSpace(c.Param("mangaId"))
	var input contract.UpdateProgressRequest
	// Bước 1: Đọc JSON có giới hạn (cấm trường lạ) và bắt buộc có ít nhất 1 trường thay đổi.
	err := httpjson.Read(c, &input)
	if err != nil || !validID(id) || (input.CurrentChapter == nil && input.Status == nil) {
		httpjson.Error(c, http.StatusBadRequest, "invalid_input", "Provide a chapter or a reading status.")
		return
	}
	// Bước 2: Kiểm tra giá trị status thuộc 1 trong 3 trạng thái hợp lệ nếu có gửi lên.
	if input.Status != nil {
		switch *input.Status {
		case contract.PlanToRead, contract.Reading, contract.Completed:
		default:
			httpjson.Error(c, http.StatusBadRequest, "invalid_status", "Choose plan-to-read, reading or completed.")
			return
		}
	}
	// Bước 3: Chỉ kiểm tra trần total_chapters qua gRPC khi người dùng sửa current_chapter.
	// Bỏ qua gRPC lúc sửa status-only giúp người dùng vẫn đổi trạng thái được kể cả khi Catalog đang sập!
	if input.CurrentChapter != nil {
		if *input.CurrentChapter < 0 {
			httpjson.Error(c, http.StatusBadRequest, "invalid_chapter", "Chapter must be zero or higher.")
			return
		}
		manga, ok := h.findManga(c, id)
		if !ok {
			return
		}
		if *input.CurrentChapter > manga.TotalChapters {
			httpjson.Error(c, http.StatusBadRequest, "invalid_chapter", "Chapter exceeds the catalog total.")
			return
		}
	}
	// Bước 4: Commit lệnh cập nhật từng phần nguyên tử (COALESCE + version+1) giới hạn theo UserID của JWT.
	// Mọi lỗi ghi (ví dụ chưa có truyện -> 404) đều dừng tại đây và KHÔNG bắn bất kỳ sự kiện TCP nào.
	user := accounts.User(c)
	entry, err := h.update(c.Request.Context(), user.UserID, id, input)
	if errors.Is(err, sql.ErrNoRows) {
		httpjson.Error(c, http.StatusNotFound, "entry_not_found", "This manga is missing from your library.")
		return
	}
	if err != nil {
		libraryError(c, err)
		return
	}
	// Bước 5: CHỈ SAU KHI SQLite commit xong mới phát TCP progress_updated tới các phiên cùng tài khoản
	// (cùng UserID, khác SessionID). Riêng TUI vừa bấm Save sẽ nhận bản ghi mới từ chính HTTP 200 bên dưới.
	if h.Publish != nil {
		h.Publish(user, entry)
	}
	c.JSON(http.StatusOK, entry)
}

func validID(id string) bool {
	return id != "" && len(id) <= 128 && !strings.Contains(id, "/")
}

func (h Handler) findManga(c *gin.Context, id string) (contract.Manga, bool) {
	if !validID(id) {
		httpjson.Error(c, http.StatusBadRequest, "invalid_id", "Enter a valid manga ID.")
		return contract.Manga{}, false
	}
	if h.Catalog == nil {
		httpjson.Error(c, http.StatusServiceUnavailable, "catalog_unavailable", "The manga catalog is unavailable.")
		return contract.Manga{}, false
	}
	manga, err := h.Catalog.GetManga(c.Request.Context(), id)
	switch {
	case err == nil:
		return manga, true
	case errors.Is(err, contract.ErrInvalidCatalogInput):
		httpjson.Error(c, http.StatusBadRequest, "invalid_id", "Enter a valid manga ID.")
	case errors.Is(err, contract.ErrMangaNotFound):
		httpjson.Error(c, http.StatusNotFound, "manga_not_found", "Manga was not found.")
	case errors.Is(err, contract.ErrCatalogUnavailable), errors.Is(err, context.DeadlineExceeded):
		httpjson.Error(c, http.StatusServiceUnavailable, "catalog_unavailable", "The manga catalog is unavailable.")
	default:
		libraryError(c, err)
	}
	return contract.Manga{}, false
}

func libraryError(c *gin.Context, err error) {
	log.Printf("library: %v", err)
	httpjson.Error(c, http.StatusInternalServerError, "library_error", "The library request failed.")
}
