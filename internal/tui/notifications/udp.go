// [LUỒNG DEMO 4 & 7 - CLIENT UDP ĐĂNG KÝ NHẬN THÔNG BÁO CỦA TUI (:9091)]
// Dùng DUY NHẤT 1 UDP socket cổng động do OS cấp để vừa gửi "subscribe" vừa nhận "new_chapter",
// giúp backend ghi đúng IP:port đang nghe từ ReadFromUDP (chạy được nhiều TUI trên cùng 1 máy).
// Tự thử lại mỗi 3s nếu mất ACK, gia hạn định kỳ mỗi 30s (so với TTL 90s ở server), và gửi "unsubscribe" khi Logout.
package notifications

import (
	"context"
	"encoding/json"
	"net"
	"time"
)

type Message struct {
	Type      string `json:"type"`
	Token     string `json:"token,omitempty"`
	MangaID   string `json:"manga_id,omitempty"`
	Chapter   int    `json:"chapter,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

// RunUDP giữ một UDP socket duy nhất mở suốt phiên đăng nhập để vừa gia hạn vừa nhận alert.
func RunUDP(ctx context.Context, address, token string, onAlert func(Message), onStatus func(string)) {
	server, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		status(onStatus, "Invalid UDP address")
		return
	}
	// Bước 1: Mở UDP socket local với port ngẫu nhiên do OS cấp (IPv4zero, port 0) để nhiều TUI trên cùng 1 máy
	// không đụng cổng và mọi datagram server trả về đều tới đúng socket này.
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4zero})
	if err != nil {
		status(onStatus, "UDP socket unavailable")
		return
	}
	defer conn.Close()
	send := func(kind string) {
		data, _ := json.Marshal(Message{Type: kind, Token: token})
		_, _ = conn.WriteToUDP(data, server)
	}
	// Bước 2: Đảm bảo gửi gói "unsubscribe" best-effort về backend khi ctx bị hủy lúc Logout.
	defer send("unsubscribe")
	// Bước 3: Gửi gói "subscribe" kèm JWT lần đầu và chờ gói xác nhận "subscribed".
	send("subscribe")
	status(onStatus, "Waiting for subscription acknowledgment")
	lastSent := time.Now()
	acknowledged := false
	// Gia hạn mỗi 30s (nhỏ hơn nhiều so với TTL 90s của server, chịu được tới 2 lần rớt gói gia hạn liên tiếp).
	renew := time.NewTicker(30 * time.Second)
	defer renew.Stop()
	buffer := make([]byte, 2048)
	for ctx.Err() == nil {
		// Bước 4: Đặt read deadline ngắn 1s để vòng lặp tự thức dậy kiểm tra lịch gia hạn 30s,
		// retry 3s và cờ hủy Logout mà không tốn CPU kiểu busy-wait.
		_ = conn.SetReadDeadline(time.Now().Add(time.Second))
		n, _, err := conn.ReadFromUDP(buffer)
		if err == nil {
			var message Message
			if json.Unmarshal(buffer[:n], &message) == nil {
				switch message.Type {
				case "subscribed":
					acknowledged = true
					status(onStatus, "Subscribed")
				case "new_chapter":
					if onAlert != nil {
						onAlert(message)
					}
				}
			}
		} else if networkError, ok := err.(net.Error); !ok || !networkError.Timeout() {
			status(onStatus, "UDP connection ended")
			return
		}
		// Bước 5: Gia hạn định kỳ mỗi 30s hoặc thoát ngay khi Logout hủy ctx.
		select {
		case <-ctx.Done():
			return
		case <-renew.C:
			send("subscribe")
			lastSent = time.Now()
			if acknowledged {
				status(onStatus, "Renewing subscription")
			}
		default:
		}
		// Bước 6: Nếu gói "subscribe" hoặc ACK "subscribed" bị thất lạc trên UDP, tự gửi lại sau mỗi 3s.
		if !acknowledged && time.Since(lastSent) > 3*time.Second {
			status(onStatus, "No UDP acknowledgment; retrying")
			send("subscribe")
			lastSent = time.Now()
		}
	}
}

func status(callback func(string), value string) {
	if callback != nil {
		callback(value)
	}
}
