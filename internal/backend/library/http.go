// [DEMO FLOW 2, 3 & 6 - PERSONAL LIBRARY HTTP HANDLERS]
// Serves GET /api/library, POST /api/library, and PUT /api/library/:mangaId/progress.
// Always scopes reads/writes to the JWT's verified UserID (never trusts client-supplied user IDs).
// Calls gRPC Catalog ONLY when validating a new manga ID or a chapter upper bound; reads and
// status-only edits keep working directly against users.db even during a Catalog outage.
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

// Catalog is the small part of Vy's gRPC adapter needed by the library.
type Catalog interface {
	GetManga(ctx context.Context, id string) (contract.Manga, error)
}

type Handler struct {
	DB      *sql.DB
	Catalog Catalog
	Publish func(contract.Identity, contract.LibraryEntry)
}

// List reads only from users.db, so My Library remains usable even when cmd/catalog is offline.
func (h Handler) List(c *gin.Context) {
	entries, err := h.list(c.Request.Context(), accounts.User(c).UserID)
	if err != nil {
		libraryError(c, err)
		return
	}
	c.JSON(http.StatusOK, contract.LibraryList{Items: entries})
}

// Add verifies the manga exists in Catalog via gRPC GetManga (application-level referential integrity)
// before inserting a starter row (chapter 0, plan-to-read, version 1) into users.db.
func (h Handler) Add(c *gin.Context) {
	var input contract.AddMangaRequest
	if err := httpjson.Read(c, &input); err != nil {
		httpjson.Error(c, http.StatusBadRequest, "invalid_input", "Enter a manga ID.")
		return
	}
	input.MangaID = strings.TrimSpace(input.MangaID)
	// Step 1: Confirm manga_id exists in the separate catalog service.
	if _, ok := h.findManga(c, input.MangaID); !ok {
		return
	}
	// Step 2: Insert into user_library (duplicate -> HTTP 409).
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

// Update handles partial progress saves (chapter and/or status).
// Flow: validate input -> check catalog upper bound (only if chapter changed) ->
// commit atomic SQLite UPDATE (version+1) -> publish TCP progress_updated -> return HTTP 200.
func (h Handler) Update(c *gin.Context) {
	id := strings.TrimSpace(c.Param("mangaId"))
	var input contract.UpdateProgressRequest
	// Step 1: Decode bounded JSON (rejects unknown fields) and require at least one field.
	err := httpjson.Read(c, &input)
	if err != nil || !validID(id) || (input.CurrentChapter == nil && input.Status == nil) {
		httpjson.Error(c, http.StatusBadRequest, "invalid_input", "Provide a chapter or a reading status.")
		return
	}
	// Step 2: Validate status enum when provided.
	if input.Status != nil {
		switch *input.Status {
		case contract.PlanToRead, contract.Reading, contract.Completed:
		default:
			httpjson.Error(c, http.StatusBadRequest, "invalid_status", "Choose plan-to-read, reading or completed.")
			return
		}
	}
	// Step 3: Validate chapter against Catalog total_chapters ONLY when current_chapter is edited.
	// Skipping gRPC on status-only edits allows status updates to succeed during a Catalog outage.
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
	// Step 4: Commit atomic partial update (COALESCE + version+1) scoped to JWT UserID.
	// Failed writes (e.g. 404 entry_not_found) return early and emit zero TCP events.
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
	// Step 5: ONLY after SQLite commits, push progress_updated over TCP to sibling sessions
	// (same UserID, different SessionID). The caller TUI uses the HTTP 200 JSON response below.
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
