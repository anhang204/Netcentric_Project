// [DEMO FLOW 0, 1 & 7 - TUI SHELL, NAVIGATION & SESSION LIFECYCLE]
// Root coordinator of the tview terminal app:
//   - Manages two context levels: appContext (process lifetime) -> sessionContext (one login)
//   - Wires F1–F6 navigation, keyboard focus transfer, and the live protocol status bar
//   - Launches background TCP Progress and UDP Alerts workers immediately upon login
//   - Cancels sessionContext on Logout to cleanly close TCP/WS sockets and send UDP unsubscribe
package shell

import (
	"context"
	"os"
	"strings"

	"github.com/anhang204/Netcentric_Project/internal/contract"
	accountui "github.com/anhang204/Netcentric_Project/internal/tui/accounts"
	chatui "github.com/anhang204/Netcentric_Project/internal/tui/chat"
	discoveryui "github.com/anhang204/Netcentric_Project/internal/tui/discovery"
	libraryui "github.com/anhang204/Netcentric_Project/internal/tui/library"
	notificationui "github.com/anhang204/Netcentric_Project/internal/tui/notifications"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func Run() error {
	app := tview.NewApplication()
	// Top-level context canceled when the TUI exits cleanly.
	appContext, cancelApp := context.WithCancel(context.Background())
	defer cancelApp()

	// For two-device LAN demo, API_ADDR / TCP_ADDR / UDP_ADDR point to Host A's LAN IPv4.
	apiAddress := setting("API_ADDR", "127.0.0.1:8080")
	apiBase := apiAddress
	if !strings.HasPrefix(apiBase, "http://") && !strings.HasPrefix(apiBase, "https://") {
		apiBase = "http://" + apiBase
	}
	api := contract.NewHTTPClient(apiBase)
	var sessionCancel context.CancelFunc
	var showLogin func()
	// showLogin is called at startup AND whenever the user clicks Logout.
	showLogin = func() {
		// Step 1 (Logout teardown): cancel the previous login's context so TCP/WS sockets close
		// and UDP sends "unsubscribe" before building a brand-new login screen.
		if sessionCancel != nil {
			sessionCancel()
			sessionCancel = nil
		}
		app.SetInputCapture(nil)
		// Step 2: Mount the Login/Register screen; onLogin transitions into showSession.
		login := accountui.NewScreen(app, appContext, api, func(token string) {
			showSession(app, appContext, api, apiAddress, token, &sessionCancel, showLogin)
		})
		app.SetRoot(login, true)
	}
	showLogin()
	return app.Run()
}

// showSession initializes all authenticated pages and starts background TCP/UDP workers for one login.
func showSession(app *tview.Application, appContext context.Context, api *contract.HTTPClient, apiAddress, token string, sessionCancel *context.CancelFunc, showLogin func()) {
	if *sessionCancel != nil {
		(*sessionCancel)()
	}
	// Child session context: canceling this on Logout tears down all network workers for this user.
	ctx, cancel := context.WithCancel(appContext)
	*sessionCancel = cancel
	status := tview.NewTextView().SetWrap(true)
	// Mutated exclusively on the tview UI event loop (via QueueUpdateDraw), so no mutex is needed.
	states := map[string]string{"TCP": "Connecting", "UDP": "Starting", "Chat": "Disconnected"}
	refreshStatus := func(protocol, value string) {
		states[protocol] = value
		status.SetText("Connections: TCP " + states["TCP"] + " · UDP " + states["UDP"] + " · chat " + states["Chat"])
	}

	// Build fresh per-session screens; WebSocket URL is derived automatically from API_ADDR.
	library := libraryui.NewScreen(app, ctx, api, token, func(value string) { refreshStatus("TCP", value) })
	wsURL := apiAddress
	if strings.HasPrefix(wsURL, "https://") {
		wsURL = "wss://" + strings.TrimPrefix(wsURL, "https://")
	} else if strings.HasPrefix(wsURL, "http://") {
		wsURL = "ws://" + strings.TrimPrefix(wsURL, "http://")
	} else {
		wsURL = "ws://" + wsURL
	}
	// Note: Chat stays Disconnected until the user explicitly selects "Join room" on F3.
	chat := chatui.NewScreen(app, ctx, strings.TrimRight(wsURL, "/")+"/ws", token, func(value string) { refreshStatus("Chat", value) })
	alerts := notificationui.NewScreen()
	// Wire Discover's "Add" action directly into library.Add so new entries appear immediately on F2.
	discovery := discoveryui.NewScreen(app, ctx, api, token, library.Add)
	pages := tview.NewPages()
	pages.AddPage("discover", discovery.View(), true, true)
	pages.AddPage("library", library.View(), true, false)
	pages.AddPage("chat", chat.View(), true, false)
	pages.AddPage("alerts", alerts.View(), true, false)
	help := tview.NewTextView().SetWrap(true).SetText(
		"MangaHub keyboard guide\n\n" +
			"F1 Discover · F2 My Library · F3 Discussion · F4 Alerts · F5 Help · F6 Menu\n" +
			"In Discover, search by title, use the arrow keys to select a result and press Enter to add it. Esc returns to search.\n" +
			"In My Library, select a manga and press Enter or Tab to edit progress. Press Esc to return to the list.\n" +
			"In Discussion, select Join room before sending a message. Alerts subscribe automatically after login.\n\n" +
			"Use Logout before changing accounts. Network status appears at the bottom of the screen.")
	help.SetBorder(true).SetTitle(" Help ")
	pages.AddPage("help", help, true, false)
	// Keyboard focus fix (Report Section 4): SwitchToPage alone leaves focus stuck on the nav bar,
	// so explicitly transfer focus into the active page container.
	showPage := func(name string) {
		pages.SwitchToPage(name)
		app.SetFocus(pages)
	}
	nav := tview.NewForm()
	nav.AddButton("Discover", func() { showPage("discover") })
	nav.AddButton("My Library", func() { showPage("library") })
	nav.AddButton("Discussion", func() { showPage("chat") })
	nav.AddButton("Alerts", func() { showPage("alerts") })
	nav.AddButton("Help", func() { showPage("help") })
	nav.AddButton("Logout", showLogin)
	shortcuts := map[tcell.Key]string{
		tcell.KeyF1: "discover", tcell.KeyF2: "library", tcell.KeyF3: "chat", tcell.KeyF4: "alerts", tcell.KeyF5: "help",
	}
	// Global shortcut capture: F1–F5 jump directly to screens; F6 returns focus to the top menu.
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if page, ok := shortcuts[event.Key()]; ok {
			showPage(page)
			return nil
		}
		if event.Key() == tcell.KeyF6 {
			app.SetFocus(nav)
			return nil
		}
		return event
	})
	layout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nav, 3, 0, true).
		AddItem(pages, 0, 1, true).
		AddItem(status, 1, 0, false)
	refreshStatus("UDP", "Starting")
	app.SetRoot(layout, true)

	// Start background network workers off the tview event loop (UI updates use QueueUpdateDraw).
	// Each callback re-checks ctx.Err() == nil to block stale events after Logout.
	remoteUDP := setting("UDP_ADDR", "127.0.0.1:9091")
	go library.RunTCP(setting("TCP_ADDR", "127.0.0.1:9090"))
	go notificationui.RunUDP(ctx, remoteUDP, token, func(message notificationui.Message) {
		app.QueueUpdateDraw(func() {
			if ctx.Err() == nil {
				alerts.Add(message)
			}
		})
	}, func(value string) {
		app.QueueUpdateDraw(func() {
			if ctx.Err() == nil {
				refreshStatus("UDP", value)
				alerts.SetConnection(value)
			}
		})
	})
}

func setting(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
