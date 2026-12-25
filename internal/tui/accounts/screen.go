// [LUỒNG DEMO 1 - MÀN HÌNH ĐĂNG NHẬP / ĐĂNG KÝ TUI]
// Gọi POST /api/auth/register hoặc POST /api/auth/login trên goroutine nền để không làm đơ terminal,
// sau đó trả JWT về cho shell.showSession thông qua QueueUpdateDraw.
package accounts

import (
	"context"
	"net/http"

	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/rivo/tview"
)

// NewScreen trả về form đăng nhập/đăng ký. Callback onLogin luôn chạy trên UI event loop của TUI.
func NewScreen(app *tview.Application, ctx context.Context, api *contract.HTTPClient, onLogin func(string)) tview.Primitive {
	username := tview.NewInputField().SetLabel("Username").SetFieldWidth(30)
	password := tview.NewInputField().SetLabel("Password").SetFieldWidth(30).SetMaskCharacter('*')
	feedback := tview.NewTextView().SetWrap(true)
	form := tview.NewForm().AddFormItem(username).AddFormItem(password)
	form.SetBorder(true).SetTitle(" Login / Register ")
	// Cờ busy chặn người dùng bấm Enter 2 lần liên tiếp gửi trùng request khi request cũ chưa trả về.
	busy := false
	submit := func(path string, login bool) {
		if busy {
			return
		}
		input := contract.Credentials{Username: username.GetText(), Password: password.GetText()}
		busy = true
		feedback.SetText("Contacting backend…")
		// Thực thi HTTP I/O ngoài UI event loop; đẩy mọi thao tác sửa giao diện về QueueUpdateDraw.
		go func() {
			var response contract.LoginResponse
			var output any
			if login {
				output = &response
			}
			err := api.Do(ctx, http.MethodPost, path, "", input, output)
			if ctx.Err() != nil {
				return
			}
			app.QueueUpdateDraw(func() {
				if ctx.Err() != nil {
					return
				}
				busy = false
				if err != nil {
					feedback.SetText(err.Error())
					return
				}
				if login {
					// Xóa trắng ô mật khẩu trước khi chuyển JWT vào shell.showSession.
					password.SetText("")
					onLogin(response.Token)
					return
				}
				feedback.SetText("Account created. Select Log in to continue.")
			})
		}()
	}
	form.AddButton("Log in", func() { submit("/api/auth/login", true) })
	form.AddButton("Register", func() { submit("/api/auth/register", false) })
	return tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(form, 9, 0, true).
		AddItem(feedback, 3, 0, false)
}
