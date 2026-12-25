// [DEMO FLOW 4 - ADMIN CHAPTER RELEASE ROUTE]
// Handles POST /api/admin/manga/:id/release (protected by both Bearer JWT + X-Admin-Demo-Key).
// Flow: drain bounded JSON body -> verify demo key -> gRPC UpdateChapters (commit catalog.db) ->
// broadcast best-effort UDP new_chapter alerts -> return HTTP 200 with updated Manga.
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
	// Layer 1 auth: tokens.RequireUser() rejects missing/invalid JWT with HTTP 401.
	router.POST("/api/admin/manga/:id/release", tokens.RequireUser(), h.Release)
}

func (h Handler) Release(c *gin.Context) {
	var input struct {
		TotalChapters int `json:"total_chapters"`
	}
	// Step 1: Read the bounded JSON body (max 16 KB) BEFORE checking the admin key.
	// Why (Report Section 4 fix): replying 403 early with Connection: close while body bytes remain
	// unread can trigger a Windows TCP RST that drops the JSON 403 response at the client.
	readErr := httpjson.Read(c, &input)
	// Step 2: Layer 2 auth (fail-closed if ADMIN_DEMO_KEY is empty or mismatched -> HTTP 403).
	if h.DemoKey == "" || c.GetHeader("X-Admin-Demo-Key") != h.DemoKey {
		httpjson.Error(c, http.StatusForbidden, "admin_key_required", "The demo admin key is invalid.")
		return
	}
	// Step 3: Validate manga ID and non-negative chapter total.
	id := strings.TrimSpace(c.Param("id"))
	if id == "" || len(id) > 128 || strings.Contains(id, "/") || readErr != nil || input.TotalChapters < 0 {
		httpjson.Error(c, http.StatusBadRequest, "invalid_input", "Enter a manga ID and a nonnegative chapter total.")
		return
	}
	if h.Catalog == nil {
		httpjson.Error(c, http.StatusServiceUnavailable, "catalog_unavailable", "The manga catalog is unavailable.")
		return
	}
	// Step 4: Commit the strictly higher chapter total in catalog.db via gRPC FIRST.
	// If this fails (non-increasing -> 400, unknown ID -> 404, catalog down -> 503), NO UDP alert is sent.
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
	// Step 5: Fan out best-effort UDP new_chapter datagrams to all active subscribers.
	if h.Alerts != nil {
		h.Alerts.Publish(item)
	}
	c.JSON(http.StatusOK, item)
}
