package discovery

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gin-gonic/gin"
)

type testCatalog struct{}

func (testCatalog) SearchManga(_ context.Context, _ string) ([]contract.Manga, error) {
	return []contract.Manga{{ID: "one-piece", Title: "One Piece", Genres: []string{"Adventure"}}}, nil
}

func (testCatalog) GetManga(_ context.Context, id string) (contract.Manga, error) {
	if id != "one-piece" {
		return contract.Manga{}, contract.ErrMangaNotFound
	}
	return contract.Manga{ID: id, Title: "One Piece", TotalChapters: 100}, nil
}

func TestDiscoveryRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	RegisterRoutes(router, testCatalog{})
	search := httptest.NewRecorder()
	router.ServeHTTP(search, httptest.NewRequest(http.MethodGet, "/api/manga?q=one", nil))
	if search.Code != http.StatusOK {
		t.Fatalf("search returned HTTP %d", search.Code)
	}
	var result struct {
		Items []contract.Manga `json:"items"`
	}
	if err := json.Unmarshal(search.Body.Bytes(), &result); err != nil || len(result.Items) != 1 || result.Items[0].ID != "one-piece" {
		t.Fatalf("wrong search response: %s (%v)", search.Body.String(), err)
	}
	detail := httptest.NewRecorder()
	router.ServeHTTP(detail, httptest.NewRequest(http.MethodGet, "/api/manga/one-piece", nil))
	if detail.Code != http.StatusOK {
		t.Fatalf("detail returned HTTP %d", detail.Code)
	}
	missing := httptest.NewRecorder()
	router.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/api/manga/missing", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing manga returned HTTP %d", missing.Code)
	}
}
