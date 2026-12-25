// [LUỒNG DEMO 1 - TÀI KHOẢN: ĐĂNG KÝ, ĐĂNG NHẬP & MIDDLEWARE JWT]
// Xử lý POST /api/auth/register, POST /api/auth/login và lớp bảo vệ Bearer JWT cho HTTP/WS.
// Mật khẩu chỉ được lưu dưới dạng chuỗi băm bcrypt có salt trong users.db.
package accounts

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/backend/httpjson"
	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const identityKey = "mangahub.identity"

type Handler struct {
	DB     *sql.DB
	Tokens *Tokens
}

// credentials kiểm tra JSON đầu vào và giới hạn độ dài.
// Lý do giới hạn mật khẩu tối đa 72 bytes: thuật toán Blowfish bên trong bcrypt chỉ nhận tối đa 72 bytes.
func credentials(c *gin.Context) (contract.Credentials, bool) {
	var input contract.Credentials
	if err := httpjson.Read(c, &input); err != nil {
		httpjson.Error(c, http.StatusBadRequest, "invalid_input", "Enter a username and password.")
		return input, false
	}
	input.Username = strings.TrimSpace(input.Username)
	if input.Username == "" || len(input.Username) > 40 || len(input.Password) < 6 || len(input.Password) > 72 {
		httpjson.Error(c, http.StatusBadRequest, "invalid_input", "Use a username of 1–40 bytes and a password of 6–72 bytes.")
		return input, false
	}
	return input, true
}

// Register băm mật khẩu bằng bcrypt và chèn nguyên tử nhờ ON CONFLICT DO NOTHING
// (tránh lỗi race condition TOCTOU khi 2 request cùng đăng ký 1 username -> trả 409 Conflict).
func (h Handler) Register(c *gin.Context) {
	input, ok := credentials(c)
	if !ok {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		accountError(c, err)
		return
	}
	result, err := h.DB.ExecContext(c.Request.Context(), `
		INSERT INTO users (username, password_hash, created_at) VALUES (?, ?, ?)
		ON CONFLICT(username) DO NOTHING`, input.Username, string(hash), time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		accountError(c, err)
		return
	}
	count, err := result.RowsAffected()
	if err != nil {
		accountError(c, err)
		return
	}
	if count == 0 {
		httpjson.Error(c, http.StatusConflict, "username_taken", "That username is already registered.")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"username": input.Username})
}

// Login kiểm tra mật khẩu khớp với hash bcrypt rồi cấp HS256 JWT kèm SessionID (sid) mới tinh.
// Cả sai username lẫn sai password đều trả cùng thông báo HTTP 401 để tránh dò tên tài khoản (user enumeration).
func (h Handler) Login(c *gin.Context) {
	input, ok := credentials(c)
	if !ok {
		return
	}
	var userID int64
	var hash string
	err := h.DB.QueryRowContext(c.Request.Context(), "SELECT id, password_hash FROM users WHERE username = ?", input.Username).Scan(&userID, &hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		accountError(c, err)
		return
	}
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(input.Password)) != nil {
		httpjson.Error(c, http.StatusUnauthorized, "bad_credentials", "Incorrect username or password.")
		return
	}
	encoded, err := h.Tokens.Issue(userID, input.Username)
	if err != nil {
		accountError(c, err)
		return
	}
	c.JSON(http.StatusOK, contract.LoginResponse{Token: encoded})
}

// RequireUser tách header "Authorization: Bearer <jwt>", xác thực chữ ký + thời hạn,
// rồi gắn contract.Identity đáng tin cậy vào Gin context (nếu lỗi trả ngay HTTP 401).
func (t *Tokens) RequireUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			identity, err := t.Verify(parts[1])
			if err == nil {
				c.Set(identityKey, identity)
				c.Next()
				return
			}
		}
		httpjson.Error(c, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
	}
}

// User được gọi bên trong các route đã đi qua middleware RequireUser.
func User(c *gin.Context) contract.Identity {
	return c.MustGet(identityKey).(contract.Identity)
}

func accountError(c *gin.Context, err error) {
	log.Printf("accounts: %v", err)
	httpjson.Error(c, http.StatusInternalServerError, "account_error", "The account request failed.")
}
