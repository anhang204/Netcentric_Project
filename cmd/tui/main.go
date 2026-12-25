// [LUỒNG DEMO 0 - KHỞI ĐỘNG: BƯỚC 3/3 - TIẾN TRÌNH TUI CLIENT]
// Điểm khởi chạy giao diện dòng lệnh (terminal client). Mỗi máy/người dùng mở 1 tiến trình riêng.
// Giao toàn bộ việc dựng giao diện, quản lý phiên đăng nhập và worker mạng cho internal/tui/shell.
package main

import (
	"log"

	"github.com/anhang204/Netcentric_Project/internal/tui/shell"
)

func main() {
	// Khởi động vòng lặp sự kiện tview bắt đầu từ màn hình Login / Register.
	if err := shell.Run(); err != nil {
		log.Fatal(err)
	}
}
