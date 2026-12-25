// [DEMO FLOW 0 - BACKEND ROUTER & HUB WIRING]
// Connects Gin HTTP routes, JWT middleware, users.db handlers, TCP Progress Hub, and WS Chat Hub.
// Discovery and Release routes are registered onto App.Router by cmd/backend/main.go.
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
	// gin.New() + gin.Recovery() catches handler panics without cluttering output with default logs.
	router := gin.New()
	router.Use(gin.Recovery())
	// Create in-memory real-time hubs: Progress (TCP :9090) and Chat (WebSocket on /ws).
	app := &App{Router: router, Progress: progress.New(tokens.Verify), chat: chat.New()}
	accountRoutes := accounts.Handler{DB: db, Tokens: tokens}
	// Inject app.Progress.Publish so committed library updates fan out to sibling TCP sessions.
	libraryRoutes := library.Handler{DB: db, Catalog: catalog, Publish: app.Progress.Publish}

	// Public endpoints: pre-demo LAN health check and account register/login.
	router.GET("/api/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	router.POST("/api/auth/register", accountRoutes.Register)
	router.POST("/api/auth/login", accountRoutes.Login)
	// Protected library endpoints: RequireUser() verifies Bearer JWT before reaching handlers.
	router.GET("/api/library", tokens.RequireUser(), libraryRoutes.List)
	router.POST("/api/library", tokens.RequireUser(), libraryRoutes.Add)
	router.PUT("/api/library/:mangaId/progress", tokens.RequireUser(), libraryRoutes.Update)
	// Protected WebSocket endpoint sharing port :8080: JWT is verified BEFORE HTTP 101 Upgrade.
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
