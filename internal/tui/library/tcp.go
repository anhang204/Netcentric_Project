// [LUỒNG DEMO 3 & 7 - CLIENT TCP NHẬN TIẾN ĐỘ ĐỌC CỦA TUI (:9090)]
// Kết nối tới cổng TCP :9090 của Backend ngay sau đăng nhập, xác thực bằng 1 dòng JSON JWT kết thúc bằng '\n',
// nhận đẩy trực tiếp progress_updated từ các thiết bị cùng tài khoản, và tự kết nối lại + reload HTTP khi rớt mạng.
package library

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/contract"
)

var errAuthRejected = errors.New("progress authentication rejected")

// RunTCP chạy trên goroutine nền suốt vòng đời của một phiên đăng nhập.
func (s *Screen) RunTCP(address string) {
	// Gọi reload HTTP ngay lập tức để người dùng thấy thư viện của mình dù TCP chưa kịp kết nối.
	go s.reload()
	for s.ctx.Err() == nil {
		if s.connection != nil {
			s.queue(func() { s.connection("Connecting") })
		}
		err := s.receive(address)
		// Nếu backend trả auth_rejected (ví dụ JWT đã hết hạn), dừng reconnect và nhắc đăng nhập lại.
		if errors.Is(err, errAuthRejected) {
			s.queue(func() {
				if s.connection != nil {
					s.connection("Sign in again")
				}
				s.feedback.SetText("Sign in again to receive progress updates.")
			})
			return
		}
		s.queue(func() {
			if s.connection != nil {
				s.connection("Disconnected")
			}
			if err != nil {
				s.feedback.SetText("Progress connection interrupted. Reconnecting…")
			}
		})
		// Chờ 2 giây trước khi tự động nối lại TCP; thoát ngay lập tức nếu Logout hủy s.ctx.
		select {
		case <-s.ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

// receive thực hiện trọn 1 vòng kết nối TCP: dial -> bắt tay auth -> đồng bộ bù HTTP -> vòng lặp đọc push.
func (s *Screen) receive(address string) error {
	// Bước 1: Mở kết nối TCP tới :9090 với connect timeout 3s.
	dialer := net.Dialer{Timeout: 3 * time.Second}
	conn, err := dialer.DialContext(s.ctx, "tcp", address)
	if err != nil {
		return err
	}
	defer conn.Close()
	// Gắn việc đóng socket vào s.ctx để khi bấm Logout thì thoát ngay khỏi lệnh ReadSlice('\n') đang block.
	stop := context.AfterFunc(s.ctx, func() { conn.Close() })
	defer stop()
	// Bước 2: Gửi {"type":"auth","token":"<jwt>"}\n và chờ phản hồi auth_ok / auth_rejected trong tối đa 5s.
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	if err := json.NewEncoder(conn).Encode(contract.TCPAuth{Type: "auth", Token: s.token}); err != nil {
		return err
	}
	frames := bufio.NewReaderSize(conn, 8192)
	line, err := frames.ReadSlice('\n')
	var auth contract.TCPAuth
	if err != nil || json.Unmarshal(line, &auth) != nil {
		return fmt.Errorf("TCP authentication failed")
	}
	if auth.Type == "auth_rejected" {
		return errAuthRejected
	}
	if auth.Type != "auth_ok" {
		return fmt.Errorf("unexpected TCP authentication reply")
	}
	// Bước 3: Gỡ deadline bắt tay và gọi GET /api/library để đồng bộ bù các thay đổi xảy ra lúc TCP bị ngắt
	// (an toàn/idempotent nhờ hàm accept() so sánh Version).
	conn.SetDeadline(time.Time{})
	if s.connection != nil {
		s.queue(func() { s.connection("Connected") })
	}
	go s.reload()
	// Bước 4: Đọc liên tục từng khung JSON kết thúc bằng '\n' được server đẩy sang từ phiên khác cùng tài khoản.
	for {
		line, err := frames.ReadSlice('\n')
		if err != nil {
			return err
		}
		var event contract.ProgressEvent
		if json.Unmarshal(line, &event) != nil || event.Type != "progress_updated" {
			continue
		}
		// Đẩy lên UI event loop và chỉ vẽ lại khi event.Version lớn hơn version đang lưu trên máy này.
		s.queue(func() {
			entry := contract.LibraryEntry{
				MangaID: event.MangaID, CurrentChapter: event.Chapter, Status: event.Status,
				UpdatedAt: event.UpdatedAt, Version: event.Version,
			}
			if s.accept(entry) {
				s.drawList()
				s.feedback.SetText(fmt.Sprintf("Updated %s to chapter %d from another session.", entry.MangaID, entry.CurrentChapter))
			}
		})
	}
}
