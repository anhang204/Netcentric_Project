// [DEMO FLOW 2 & 6 - DISCOVERY HTTP ROUTES -> gRPC CATALOG]
// Bridges TUI Discover screen (GET /api/manga?q=..., GET /api/manga/:id) to cmd/catalog via gRPC.
// Maps catalog downtime/timeouts cleanly to JSON HTTP 503 (catalog_unavailable).
package discovery

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/anhang204/Netcentric_Project/internal/backend/httpjson"
	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gin-gonic/gin"
)

type Catalog interface {
	SearchManga(context.Context, string) ([]contract.Manga, error)
	GetManga(context.Context, string) (contract.Manga, error)
}

type Handler struct{ Catalog Catalog }

func RegisterRoutes(router *gin.Engine, catalog Catalog) {
	h := Handler{Catalog: catalog}
	router.GET("/api/manga", h.Search)
	router.GET("/api/manga/:id", h.Get)
}

// Search forwards the query string to catalogclient.SearchManga (empty q lists all 30 manga).
func (h Handler) Search(c *gin.Context) {
	if h.Catalog == nil {
		httpjson.Error(c, http.StatusServiceUnavailable, "catalog_unavailable", "The manga catalog is unavailable.")
		return
	}
	items, err := h.Catalog.SearchManga(c.Request.Context(), c.Query("q"))
	if err != nil {
		catalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, contractMangaList{Items: items})
}

// Get validates manga ID format before calling catalogclient.GetManga (unknown ID -> HTTP 404).
func (h Handler) Get(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if id == "" || len(id) > 128 || strings.Contains(id, "/") {
		httpjson.Error(c, http.StatusBadRequest, "invalid_id", "Enter a valid manga ID.")
		return
	}
	if h.Catalog == nil {
		httpjson.Error(c, http.StatusServiceUnavailable, "catalog_unavailable", "The manga catalog is unavailable.")
		return
	}
	item, err := h.Catalog.GetManga(c.Request.Context(), id)
	if err != nil {
		catalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

type contractMangaList struct {
	Items []contract.Manga `json:"items"`
}

// catalogError translates domain errors from catalogclient into consistent HTTP error codes.
func catalogError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, contract.ErrInvalidCatalogInput):
		httpjson.Error(c, http.StatusBadRequest, "invalid_id", "Enter a valid manga ID.")
	case errors.Is(err, contract.ErrMangaNotFound):
		httpjson.Error(c, http.StatusNotFound, "manga_not_found", "Manga was not found.")
	case errors.Is(err, contract.ErrCatalogUnavailable), errors.Is(err, context.DeadlineExceeded):
		httpjson.Error(c, http.StatusServiceUnavailable, "catalog_unavailable", "The manga catalog is unavailable.")
	default:
		httpjson.Error(c, http.StatusInternalServerError, "catalog_error", "The catalog request failed.")
	}
}
