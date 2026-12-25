// [HÀM HỖ TRỢ BACKEND - ĐỌC JSON NGHIÊM NGẶT & PHẢN HỒI LỖI CHUẨN]
// Thực thi đọc request phòng thủ (defensive parsing) thống nhất trên mọi handler HTTP của Gin.
package httpjson

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gin-gonic/gin"
)

// Read giải mã đúng 1 đối tượng JSON có giới hạn dung lượng vào value.
// 3 lớp bảo vệ quan trọng:
//   - MaxBytesReader(16 KB): chống tấn công DoS cạn RAM bằng body khổng lồ
//   - DisallowUnknownFields(): từ chối các trường lạ (ví dụ kẻ xấu chèn giả "user_id" vào JSON body)
//   - Kiểm tra token thừa phía sau: đảm bảo không nối nhiều JSON object trong 1 body
func Read(c *gin.Context, value any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16*1024)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return errors.New("expected one JSON value")
	}
	return nil
}

// Error ngắt chuỗi xử lý Gin và trả lỗi JSON chuẩn {"error":{"code","message"}}.
func Error(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, contract.ErrorResponse{
		Error: contract.ErrorDetail{Code: code, Message: message},
	})
}
