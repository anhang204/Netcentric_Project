// [LUỒNG DEMO 1 - CẤP PHÁT & XÁC THỰC JWT]
// Dùng chung trên cả 4 giao thức của backend: HTTP REST, WebSocket /ws, TCP :9090 và UDP :9091.
// Mỗi lần đăng nhập tạo 1 SessionID (sid) ngẫu nhiên để TCP biết chỉ đẩy update tới phiên còn lại.
package accounts

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/golang-jwt/jwt/v5"
)

type Tokens struct {
	secret []byte
}

type claims struct {
	Username  string `json:"username"`
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

// NewTokens yêu cầu khóa bí mật tối thiểu 32 bytes (đủ 256-bit entropy cho HMAC-SHA256).
func NewTokens(secret string) (*Tokens, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT_SECRET must have at least 32 bytes")
	}
	return &Tokens{secret: []byte(secret)}, nil
}

// Issue tạo JWT HS256 có hạn 8 giờ chứa userID (sub), username và 16 byte ngẫu nhiên sid từ crypto/rand.
func (t *Tokens) Issue(userID int64, username string) (string, error) {
	var sessionID [16]byte
	if _, err := rand.Read(sessionID[:]); err != nil {
		return "", err
	}
	now := time.Now()
	data := claims{
		Username:  username,
		SessionID: hex.EncodeToString(sessionID[:]),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "mangahub",
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(8 * time.Hour)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, data).SignedString(t.secret)
}

// Verify khóa cứng thuật toán HS256 (chống tấn công alg=none / algorithm confusion), kiểm tra issuer "mangahub"
// và bắt buộc có hạn exp, trả về contract.Identity kèm ExpiresAt để đặt read deadline cho socket TCP/WS.
func (t *Tokens) Verify(encoded string) (contract.Identity, error) {
	var data claims
	token, err := jwt.ParseWithClaims(encoded, &data, func(_ *jwt.Token) (any, error) {
		return t.secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("mangahub"), jwt.WithExpirationRequired())
	if err != nil || !token.Valid {
		return contract.Identity{}, errors.New("invalid login token")
	}
	userID, err := strconv.ParseInt(data.Subject, 10, 64)
	if err != nil || userID < 1 || data.Username == "" || data.SessionID == "" {
		return contract.Identity{}, errors.New("invalid login identity")
	}
	return contract.Identity{
		UserID: userID, Username: data.Username, SessionID: data.SessionID, ExpiresAt: data.ExpiresAt.Time,
	}, nil
}
