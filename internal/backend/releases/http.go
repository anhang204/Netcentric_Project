// [LUỒNG DEMO 4 - API PHÁT HÀNH CHAPTER MỚI (ADMIN RELEASE)]
// Xử lý POST /api/admin/manga/:id/release (bảo vệ 2 lớp: Bearer JWT + X-Admin-Demo-Key).
// Luồng: đọc sạch JSON body -> kiểm tra demo key -> gRPC UpdateChapters (commit catalog.db) ->
// phát thông báo UDP new_chapter best-effort -> trả HTTP 200 kèm thông tin Manga mới.
package releases

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/anhang204/Netcentric_Project/internal/backend/accounts"
	"github.com/anhang204/Netcentric_Project/internal/backend/httpjson"
	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gin-gonic/gin"
)

type Catalog interface {
	UpdateChapters(context.Context, string, int) (contract.Manga, error)
}

type Publisher interface{ Publish(contract.Manga) }

type Handler struct {
	Catalog Catalog
	Alerts  Publisher
	DemoKey string
}

func RegisterRoutes(router *gin.Engine, tokens *accounts.Tokens, catalog Catalog, alerts Publisher, demoKey string) {
	h := Handler{Catalog: catalog, Alerts: alerts, DemoKey: demoKey}
	// Bảo vệ lớp 1: middleware tokens.RequireUser() từ chối thiếu/sai JWT bằng HTTP 401.
	router.POST("/api/admin/manga/:id/release", tokens.RequireUser(), h.Release)
}

func (h Handler) Release(c *gin.Context) {
	var input struct {
		TotalChapters int `json:"total_chapters"`
	}
	// Bước 1: Đọc sạch JSON body (giới hạn 16 KB) TRƯỚC KHI kiểm tra admin key.
	// Lý do sửa lỗi (Report Mục 4): nếu trả 403 và đóng socket với Connection: close trong khi body chưa đọc,
	// TCP stack trên Windows sẽ gửi TCP RST làm client mất luôn gói phản hồi JSON 403.
	readErr := httpjson.Read(c, &input)
	// Bước 2: Bảo vệ lớp 2 (fail-closed: nếu chưa đặt ADMIN_DEMO_KEY hoặc sai header -> trả HTTP 403).
	if h.DemoKey == "" || c.GetHeader("X-Admin-Demo-Key") != h.DemoKey {
		httpjson.Error(c, http.StatusForbidden, "admin_key_required", "The demo admin key is invalid.")
		return
	}
	// Bước 3: Kiểm tra ID truyện hợp lệ và số chapter không âm.
	id := strings.TrimSpace(c.Param("id"))
	if id == "" || len(id) > 128 || strings.Contains(id, "/") || readErr != nil || input.TotalChapters < 0 {
		httpjson.Error(c, http.StatusBadRequest, "invalid_input", "Enter a manga ID and a nonnegative chapter total.")
		return
	}
	if h.Catalog == nil {
		httpjson.Error(c, http.StatusServiceUnavailable, "catalog_unavailable", "The manga catalog is unavailable.")
		return
	}
	// Bước 4: Ghi tổng chapter mới (phải lớn hơn hiện tại) xuống catalog.db qua gRPC TRƯỚC.
	// Nếu thất bại (không tăng -> 400, sai ID -> 404, catalog tắt -> 503), KHÔNG gửi gói UDP nào.
	item, err := h.Catalog.UpdateChapters(c.Request.Context(), id, input.TotalChapters)
	if err != nil {
		switch {
		case errors.Is(err, contract.ErrInvalidCatalogInput):
			httpjson.Error(c, http.StatusBadRequest, "invalid_release", "The chapter total must be higher than the current total.")
		case errors.Is(err, contract.ErrMangaNotFound):
			httpjson.Error(c, http.StatusNotFound, "manga_not_found", "Manga was not found.")
		case errors.Is(err, contract.ErrCatalogUnavailable), errors.Is(err, context.DeadlineExceeded):
			httpjson.Error(c, http.StatusServiceUnavailable, "catalog_unavailable", "The manga catalog is unavailable.")
		default:
			httpjson.Error(c, http.StatusInternalServerError, "release_error", "The chapter release failed.")
		}
		return
	}
	// Bước 5: Phát datagram UDP new_chapter best-effort tới toàn bộ subscriber còn hạn.
	if h.Alerts != nil {
		h.Alerts.Publish(item)
	}
	c.JSON(http.StatusOK, item)
}
