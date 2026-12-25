// [LUỒNG DEMO 0, 1 & 7 - KHUNG ĐIỀU HƯỚNG TUI & VÒNG ĐỜI PHIÊN ĐĂNG NHẬP]
// Bộ điều phối gốc của ứng dụng terminal tview:
//   - Quản lý 2 tầng context: appContext (suốt đời app) -> sessionContext (1 lần đăng nhập)
//   - Gắn phím tắt F1–F6, chuyển keyboard focus đúng trang và thanh trạng thái kết nối phía đáy
//   - Tự khởi chạy luồng nền TCP Progress và UDP Alerts ngay sau khi đăng nhập
//   - Hủy sessionContext khi Logout để đóng sạch TCP/WS và gửi gói UDP unsubscribe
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
	// Context cấp ứng dụng, bị hủy khi thoát hoàn toàn TUI.
	appContext, cancelApp := context.WithCancel(context.Background())
	defer cancelApp()

	// Khi demo 2 máy qua LAN, API_ADDR / TCP_ADDR / UDP_ADDR cùng trỏ tới địa chỉ IPv4 LAN của máy An.
	apiAddress := setting("API_ADDR", "127.0.0.1:8080")
	apiBase := apiAddress
	if !strings.HasPrefix(apiBase, "http://") && !strings.HasPrefix(apiBase, "https://") {
		apiBase = "http://" + apiBase
	}
	api := contract.NewHTTPClient(apiBase)
	var sessionCancel context.CancelFunc
	var showLogin func()
	// showLogin chạy lúc mới mở app VÀ mỗi khi người dùng bấm nút Logout.
	showLogin = func() {
		// Bước 1 (dọn dẹp khi Logout): hủy context của phiên cũ để socket TCP/WS đóng ngay lập tức
		// và goroutine UDP kịp gửi "unsubscribe" trước khi dựng màn hình Login mới.
		if sessionCancel != nil {
			sessionCancel()
			sessionCancel = nil
		}
		app.SetInputCapture(nil)
		// Bước 2: Gắn màn hình Login/Register; khi login thành công callback onLogin sẽ gọi showSession.
		login := accountui.NewScreen(app, appContext, api, func(token string) {
			showSession(app, appContext, api, apiAddress, token, &sessionCancel, showLogin)
		})
		app.SetRoot(login, true)
	}
	showLogin()
	return app.Run()
}

// showSession dựng đầy đủ các màn hình sau đăng nhập và khởi chạy nền TCP/UDP cho phiên này.
func showSession(app *tview.Application, appContext context.Context, api *contract.HTTPClient, apiAddress, token string, sessionCancel *context.CancelFunc, showLogin func()) {
	if *sessionCancel != nil {
		(*sessionCancel)()
	}
	// Context con gắn riêng cho phiên đăng nhập này; hủy nó lúc Logout sẽ dọn sạch mọi goroutine mạng.
	ctx, cancel := context.WithCancel(appContext)
	*sessionCancel = cancel
	status := tview.NewTextView().SetWrap(true)
	// Map states chỉ được sửa duy nhất trên UI event loop của tview (qua QueueUpdateDraw) nên không bị data race.
	states := map[string]string{"TCP": "Connecting", "UDP": "Starting", "Chat": "Disconnected"}
	refreshStatus := func(protocol, value string) {
		states[protocol] = value
		status.SetText("Connections: TCP " + states["TCP"] + " · UDP " + states["UDP"] + " · chat " + states["Chat"])
	}

	// Tạo mới hoàn toàn các màn hình cho mỗi lần đăng nhập; URL WebSocket được suy tự động từ API_ADDR.
	library := libraryui.NewScreen(app, ctx, api, token, func(value string) { refreshStatus("TCP", value) })
	wsURL := apiAddress
	if strings.HasPrefix(wsURL, "https://") {
		wsURL = "wss://" + strings.TrimPrefix(wsURL, "https://")
	} else if strings.HasPrefix(wsURL, "http://") {
		wsURL = "ws://" + strings.TrimPrefix(wsURL, "http://")
	} else {
		wsURL = "ws://" + wsURL
	}
	// Lưu ý: Chat giữ trạng thái Disconnected cho đến khi người dùng vào F3 bấm "Join room".
	chat := chatui.NewScreen(app, ctx, strings.TrimRight(wsURL, "/")+"/ws", token, func(value string) { refreshStatus("Chat", value) })
	alerts := notificationui.NewScreen()
	// Nối hành động thêm truyện của Discover trực tiếp vào library.Add để truyện hiện ngay bên F2.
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
	// Bản sửa lỗi Keyboard Focus (Report Mục 4): SwitchToPage chỉ đổi trang hiển thị mà để kẹt focus
	// ở thanh menu nav, nên phải gọi thêm app.SetFocus(pages) để gõ phím ngay được vào trang mới.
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
	// Bắt phím tắt toàn cục: F1–F5 nhảy thẳng vào từng màn hình; F6 đưa focus về thanh menu trên cùng.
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

	// Chạy I/O mạng trên goroutine nền (tách khỏi UI loop); mọi cập nhật widget đi qua QueueUpdateDraw.
	// Kiểm tra lại ctx.Err() == nil bên trong callback để chặn sự kiện trễ của tài khoản cũ sau khi Logout.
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
