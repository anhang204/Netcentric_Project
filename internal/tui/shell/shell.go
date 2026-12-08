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
	"github.com/rivo/tview"
)

func Run() error {
	app := tview.NewApplication()
	appContext, cancelApp := context.WithCancel(context.Background())
	defer cancelApp()

	apiAddress := setting("API_ADDR", "127.0.0.1:8080")
	apiBase := apiAddress
	if !strings.HasPrefix(apiBase, "http://") && !strings.HasPrefix(apiBase, "https://") {
		apiBase = "http://" + apiBase
	}
	api := contract.NewHTTPClient(apiBase)
	var sessionCancel context.CancelFunc
	var showLogin func()
	showLogin = func() {
		if sessionCancel != nil {
			sessionCancel()
			sessionCancel = nil
		}
		login := accountui.NewScreen(app, appContext, api, func(token string) {
			showSession(app, appContext, api, apiAddress, token, &sessionCancel, showLogin)
		})
		app.SetRoot(login, true)
	}
	showLogin()
	return app.Run()
}

func showSession(app *tview.Application, appContext context.Context, api *contract.HTTPClient, apiAddress, token string, sessionCancel *context.CancelFunc, showLogin func()) {
	if *sessionCancel != nil {
		(*sessionCancel)()
	}
	ctx, cancel := context.WithCancel(appContext)
	*sessionCancel = cancel
	status := tview.NewTextView().SetWrap(true)
	states := map[string]string{"TCP": "Connecting", "UDP": "Starting", "Chat": "Disconnected"}
	refreshStatus := func(protocol, value string) {
		states[protocol] = value
		status.SetText("Connections: TCP " + states["TCP"] + " · UDP " + states["UDP"] + " · chat " + states["Chat"])
	}

	library := libraryui.NewScreen(app, ctx, api, token, func(value string) { refreshStatus("TCP", value) })
	wsURL := apiAddress
	if strings.HasPrefix(wsURL, "https://") {
		wsURL = "wss://" + strings.TrimPrefix(wsURL, "https://")
	} else if strings.HasPrefix(wsURL, "http://") {
		wsURL = "ws://" + strings.TrimPrefix(wsURL, "http://")
	} else {
		wsURL = "ws://" + wsURL
	}
	chat := chatui.NewScreen(app, ctx, strings.TrimRight(wsURL, "/")+"/ws", token, func(value string) { refreshStatus("Chat", value) })
	alerts := notificationui.NewScreen()
	discovery := discoveryui.NewScreen(app, ctx, api, token, func(manga contract.Manga) {
		library.Add(manga, func(err error) {
			if err == nil {
				refreshStatus("TCP", states["TCP"])
			}
		})
	})
	pages := tview.NewPages()
	pages.AddPage("discover", discovery.View(), true, true)
	pages.AddPage("library", library.View(), true, true)
	pages.AddPage("chat", chat.View(), true, true)
	pages.AddPage("alerts", alerts.View(), true, true)
	help := tview.NewTextView().SetWrap(true).SetText(
		"MangaHub keyboard guide\n\n" +
			"Use the buttons at the top to switch screens. In Search, enter a title and press Enter or Search.\n" +
			"In My Library, select a manga and press Enter or Tab to edit progress. Press Esc to return to the list.\n" +
			"In Discussion, select Join room before sending a message. Alerts subscribe automatically after login.\n\n" +
			"Use Logout before changing accounts. Network status appears at the bottom of the screen.")
	help.SetBorder(true).SetTitle(" Help ")
	pages.AddPage("help", help, true, true)
	showPage := func(name string) { pages.SwitchToPage(name) }
	nav := tview.NewForm()
	nav.AddButton("Discover", func() { showPage("discover") })
	nav.AddButton("My Library", func() { showPage("library") })
	nav.AddButton("Discussion", func() { showPage("chat") })
	nav.AddButton("Alerts", func() { showPage("alerts") })
	nav.AddButton("Help", func() { showPage("help") })
	nav.AddButton("Logout", showLogin)
	layout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nav, 3, 0, true).
		AddItem(pages, 0, 1, true).
		AddItem(status, 1, 0, false)
	refreshStatus("UDP", "Starting")
	app.SetRoot(layout, true)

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
