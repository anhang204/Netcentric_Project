// [CLIENT DÙNG CHUNG - HTTP JSON CHO TUI]
// Lớp gọi HTTP REST dùng chung cho các màn hình TUI (Accounts, Discover, Library).
// Tự động gắn Bearer JWT, đặt timeout 5s và đọc thông điệp lỗi chuẩn ErrorResponse từ backend.
package contract

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// HTTPClient được các màn hình TUI dùng chung để gọi API của Gin.
type HTTPClient struct {
	baseURL string
	client  *http.Client
}

func NewHTTPClient(baseURL string) *HTTPClient {
	// Timeout 5 giây đảm bảo TUI không bao giờ bị treo vô hạn khi backend không phản hồi.
	return &HTTPClient{baseURL: strings.TrimRight(baseURL, "/"), client: &http.Client{Timeout: 5 * time.Second}}
}

func (api *HTTPClient) Do(ctx context.Context, method, path, token string, input, output any) error {
	// Bước 1: Mã hóa dữ liệu JSON đầu vào nếu có.
	var body io.Reader
	if input != nil {
		encoded, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(encoded)
	}
	// Bước 2: Tạo HTTP request gắn context để khi Logout/thoát app thì hủy ngay request đang chạy.
	req, err := http.NewRequestWithContext(ctx, method, api.baseURL+path, body)
	if err != nil {
		return err
	}
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	// Bước 3: Gửi request và giới hạn kích thước đọc phản hồi tối đa 1 MiB.
	res, err := api.client.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach the backend: %w", err)
	}
	defer res.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(res.Body, 1024*1024))
	// Bước 4: Nếu mã HTTP không phải 2xx, đọc JSON ErrorResponse để hiển thị thông báo dễ hiểu lên TUI.
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var failure ErrorResponse
		if decoder.Decode(&failure) == nil && failure.Error.Message != "" {
			return fmt.Errorf("%s (HTTP %d)", failure.Error.Message, res.StatusCode)
		}
		return fmt.Errorf("request failed (HTTP %d)", res.StatusCode)
	}
	// Bước 5: Giải mã JSON thành công, hoặc xả sạch body để giữ kết nối HTTP keep-alive tái sử dụng.
	if output != nil {
		return decoder.Decode(output)
	}
	io.Copy(io.Discard, res.Body)
	return nil
}
