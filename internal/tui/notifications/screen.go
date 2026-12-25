// [LUỒNG DEMO 4 - MÀN HÌNH THÔNG BÁO ALERTS (F4)]
// Hiển thị các gói thông báo ra chapter mới nhận qua UDP (giữ tối đa 100 mục mới nhất)
// và hiện trạng thái đăng ký UDP ("Waiting...", "Subscribed", "Renewing...").
package notifications

import (
	"fmt"

	"github.com/rivo/tview"
)

type Screen struct {
	view     *tview.Flex
	list     *tview.List
	feedback *tview.TextView
}

func NewScreen() *Screen {
	s := &Screen{list: tview.NewList(), feedback: tview.NewTextView().SetWrap(true)}
	s.list.SetBorder(true).SetTitle(" New Chapter Alerts ")
	s.feedback.SetText("Sign in to subscribe to release alerts.")
	s.view = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(s.list, 0, 1, true).
		AddItem(s.feedback, 2, 0, false)
	return s
}

func (s *Screen) View() *tview.Flex { return s.view }

func (s *Screen) SetConnection(status string) { s.feedback.SetText("UDP: " + status) }

// Add chèn 1 thông báo new_chapter trên UI event loop, tự xóa mục cũ nhất nếu đã đủ 100 dòng.
func (s *Screen) Add(message Message) {
	if s.list.GetItemCount() >= 100 {
		s.list.RemoveItem(0)
	}
	s.list.AddItem(tview.Escape(message.MangaID), fmt.Sprintf("New chapter: %d", message.Chapter), 0, nil)
	s.feedback.SetText("Received a new chapter alert.")
}
