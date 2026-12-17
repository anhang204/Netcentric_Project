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
	router.POST("/api/admin/manga/:id/release", tokens.RequireUser(), h.Release)
}

func (h Handler) Release(c *gin.Context) {
	var input struct {
		TotalChapters int `json:"total_chapters"`
	}
	// Read the bounded JSON body before replying so closing the connection does not discard the response.
	readErr := httpjson.Read(c, &input)
	if h.DemoKey == "" || c.GetHeader("X-Admin-Demo-Key") != h.DemoKey {
		httpjson.Error(c, http.StatusForbidden, "admin_key_required", "The demo admin key is invalid.")
		return
	}
	id := strings.TrimSpace(c.Param("id"))
	if id == "" || len(id) > 128 || strings.Contains(id, "/") || readErr != nil || input.TotalChapters < 0 {
		httpjson.Error(c, http.StatusBadRequest, "invalid_input", "Enter a manga ID and a nonnegative chapter total.")
		return
	}
	if h.Catalog == nil {
		httpjson.Error(c, http.StatusServiceUnavailable, "catalog_unavailable", "The manga catalog is unavailable.")
		return
	}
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
	if h.Alerts != nil {
		h.Alerts.Publish(item)
	}
	c.JSON(http.StatusOK, item)
}
