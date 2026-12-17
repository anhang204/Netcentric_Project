package releases

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/backend/accounts"
	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gin-gonic/gin"
)

const testSecret = "vy-release-test-secret-with-32-bytes"

type releaseCatalog struct{ result contract.Manga }

func (c *releaseCatalog) UpdateChapters(_ context.Context, id string, total int) (contract.Manga, error) {
	if total <= c.result.TotalChapters {
		return contract.Manga{}, contract.ErrInvalidCatalogInput
	}
	c.result.ID = id
	c.result.TotalChapters = total
	return c.result, nil
}

func TestWrongAdminKeyReturnsJSONWithConnectionClose(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tokens, err := accounts.NewTokens(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(4, "alice")
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	RegisterRoutes(router, tokens, nil, nil, "demo-key")
	server := httptest.NewServer(router)
	defer server.Close()
	address := server.Listener.Addr().String()
	conn, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	body := `{"total_chapters":101}`
	_, err = fmt.Fprintf(conn, "POST /api/admin/manga/one-piece/release HTTP/1.1\r\nHost: %s\r\nAuthorization: Bearer %s\r\nX-Admin-Demo-Key: wrong-key\r\nContent-Type: application/json\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", address, token, len(body))
	if err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(conn)
	conn.SetReadDeadline(time.Now().Add(150 * time.Millisecond))
	_, earlyErr := reader.Peek(1)
	var timeout net.Error
	if !errors.As(earlyErr, &timeout) || !timeout.Timeout() {
		t.Fatalf("server replied or closed before the request body arrived: %v", earlyErr)
	}
	conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.WriteString(conn, body); err != nil {
		t.Fatal(err)
	}
	response, err := http.ReadResponse(reader, &http.Request{Method: http.MethodPost})
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var envelope contract.ErrorResponse
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusForbidden || envelope.Error.Code != "admin_key_required" {
		t.Fatalf("want JSON 403 admin_key_required, got %d %+v", response.StatusCode, envelope)
	}
}

type alertRecorder struct{ item contract.Manga }

func (a *alertRecorder) Publish(item contract.Manga) { a.item = item }

func TestReleaseRequiresJWTAndDemoKeyThenPublishes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tokens, err := accounts.NewTokens(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.Issue(4, "alice")
	if err != nil {
		t.Fatal(err)
	}
	catalog := &releaseCatalog{result: contract.Manga{TotalChapters: 100}}
	alerts := &alertRecorder{}
	router := gin.New()
	RegisterRoutes(router, tokens, catalog, alerts, "demo-key")
	request := func(key, auth string, body string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/admin/manga/one-piece/release", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("X-Admin-Demo-Key", key)
		}
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		router.ServeHTTP(recorder, req)
		return recorder
	}
	if got := request("demo-key", "", `{"total_chapters":101}`); got.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated release returned HTTP %d", got.Code)
	}
	if got := request("wrong-key", token, `{"total_chapters":101}`); got.Code != http.StatusForbidden {
		t.Fatalf("wrong admin key returned HTTP %d", got.Code)
	}
	if got := request("demo-key", token, `{"total_chapters":101}`); got.Code != http.StatusOK {
		t.Fatalf("valid release returned HTTP %d: %s", got.Code, got.Body.String())
	}
	if alerts.item.ID != "one-piece" || alerts.item.TotalChapters != 101 {
		t.Fatalf("release was not published: %+v", alerts.item)
	}
	if got := request("demo-key", token, `{"total_chapters":100}`); got.Code != http.StatusBadRequest {
		t.Fatalf("non-increasing release returned HTTP %d", got.Code)
	}
	if alerts.item.TotalChapters != 101 {
		t.Fatal(errors.New("failed release changed the alert"))
	}
}
