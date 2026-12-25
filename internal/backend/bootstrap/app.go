// [LUỒNG DEMO 0 - LẮP RÁP ROUTER & HUB CỦA BACKEND]
// Kết nối các route HTTP của Gin, middleware kiểm tra JWT, các handler dùng users.db, TCP Progress Hub và WS Chat Hub.
// Route Discovery và Release được gắn thêm vào App.Router từ cmd/backend/main.go.
package bootstrap

import (
	"database/sql"
	"net/http"

	"github.com/anhang204/Netcentric_Project/internal/backend/accounts"
	"github.com/anhang204/Netcentric_Project/internal/backend/chat"
	"github.com/anhang204/Netcentric_Project/internal/backend/httpjson"
	"github.com/anhang204/Netcentric_Project/internal/backend/library"
	"github.com/anhang204/Netcentric_Project/internal/backend/progress"
	"github.com/gin-gonic/gin"
)

type App struct {
	Router   *gin.Engine
	Progress *progress.Hub
	chat     *chat.Hub
}

func New(db *sql.DB, tokens *accounts.Tokens, catalog library.Catalog) *App {
	// Dùng gin.New() + gin.Recovery() để bắt panic của từng request mà không làm nhiễu log stdout bằng gin.Logger().
	router := gin.New()
	router.Use(gin.Recovery())
	// Khởi tạo 2 hub chạy trên RAM (in-memory): Progress (TCP :9090) và Chat (WebSocket /ws).
	app := &App{Router: router, Progress: progress.New(tokens.Verify), chat: chat.New()}
	accountRoutes := accounts.Handler{DB: db, Tokens: tokens}
	// Truyền hàm app.Progress.Publish vào libraryRoutes để sau khi commit DB thì đẩy ngay sự kiện TCP.
	libraryRoutes := library.Handler{DB: db, Catalog: catalog, Publish: app.Progress.Publish}

	// Các route công khai: kiểm tra kết nối LAN (/api/health) và đăng ký/đăng nhập.
	router.GET("/api/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	router.POST("/api/auth/register", accountRoutes.Register)
	router.POST("/api/auth/login", accountRoutes.Login)
	// Các route thư viện có bảo vệ: middleware RequireUser() xác thực Bearer JWT trước khi vào handler.
	router.GET("/api/library", tokens.RequireUser(), libraryRoutes.List)
	router.POST("/api/library", tokens.RequireUser(), libraryRoutes.Add)
	router.PUT("/api/library/:mangaId/progress", tokens.RequireUser(), libraryRoutes.Update)
	// Endpoint WebSocket dùng chung cổng :8080: xác thực JWT NGAY TRƯỚC KHI nâng cấp HTTP 101 Upgrade.
	router.GET("/ws", tokens.RequireUser(), func(c *gin.Context) {
		app.chat.Handle(c.Writer, c.Request, accounts.User(c))
	})
	router.NoRoute(func(c *gin.Context) {
		httpjson.Error(c, http.StatusNotFound, "route_not_found", "That endpoint does not exist.")
	})
	return app
}

func (a *App) Close() {
	a.Progress.Close()
	a.chat.Close()
}
